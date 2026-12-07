// Command ai-diagnose sends CI failure context (failed job logs, test output,
// PR diff) to a model on Amazon Bedrock via the Converse API and writes a
// Markdown root-cause summary suitable for posting as a PR comment.
//
// The model is selected with -model (or BEDROCK_MODEL_ID), so any Bedrock
// text model that supports Converse can be used without code changes.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime/types"
)

func main() {
	var (
		logsPath     = flag.String("logs", "", "path to failed job logs (gh run view --log-failed)")
		testLogPath  = flag.String("test-log", "", "path to go test output (optional)")
		diffPath     = flag.String("diff", "", "path to PR diff (optional)")
		outPath      = flag.String("out", "comment.md", "where to write the Markdown comment")
		modelID      = flag.String("model", os.Getenv("BEDROCK_MODEL_ID"), "Bedrock model ID")
		runURL       = flag.String("run-url", "", "URL of the failed workflow run (shown in the footer)")
		maxLogBytes  = flag.Int("max-log-bytes", 40_000, "keep at most this many bytes from the end of the job logs")
		maxTestBytes = flag.Int("max-test-bytes", 20_000, "keep at most this many bytes from the end of the test output")
		maxDiffBytes = flag.Int("max-diff-bytes", 30_000, "keep at most this many bytes from the start of the diff")
		maxTokens    = flag.Int("max-tokens", 1500, "maximum output tokens")
		dryRun       = flag.Bool("dry-run", false, "print the prompt and exit without calling Bedrock")
	)
	flag.Parse()

	if *logsPath == "" {
		log.Fatal("-logs is required")
	}

	in := Inputs{
		JobLogs: tail(cleanLog(readOptional(*logsPath)), *maxLogBytes),
		TestLog: tail(cleanLog(readOptional(*testLogPath)), *maxTestBytes),
		Diff:    head(readOptional(*diffPath), *maxDiffBytes),
		RunURL:  *runURL,
		ModelID: *modelID,
	}
	if in.JobLogs == "" && in.TestLog == "" {
		log.Fatal("no log content found; nothing to diagnose")
	}

	userPrompt := BuildUserPrompt(in)

	if *dryRun {
		fmt.Println("=== SYSTEM ===\n" + SystemPrompt)
		fmt.Println("=== USER ===\n" + userPrompt)
		return
	}
	if in.ModelID == "" {
		log.Fatal("model ID missing: pass -model or set BEDROCK_MODEL_ID")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	answer, usage, err := converse(ctx, in.ModelID, userPrompt, int32(*maxTokens))
	if err != nil {
		log.Fatalf("bedrock converse: %v", err)
	}

	comment := RenderComment(answer, in, usage)
	if err := os.WriteFile(*outPath, []byte(comment), 0o644); err != nil {
		log.Fatalf("write %s: %v", *outPath, err)
	}
	log.Printf("wrote %s (input tokens: %d, output tokens: %d)", *outPath, usage.InputTokens, usage.OutputTokens)
}

// Usage holds token counts reported by Bedrock.
type Usage struct {
	InputTokens  int32
	OutputTokens int32
}

func converse(ctx context.Context, modelID, userPrompt string, maxTokens int32) (string, Usage, error) {
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return "", Usage{}, fmt.Errorf("load AWS config: %w", err)
	}
	client := bedrockruntime.NewFromConfig(cfg)

	out, err := client.Converse(ctx, &bedrockruntime.ConverseInput{
		ModelId: aws.String(modelID),
		System: []types.SystemContentBlock{
			&types.SystemContentBlockMemberText{Value: SystemPrompt},
		},
		Messages: []types.Message{{
			Role:    types.ConversationRoleUser,
			Content: []types.ContentBlock{&types.ContentBlockMemberText{Value: userPrompt}},
		}},
		InferenceConfig: &types.InferenceConfiguration{
			MaxTokens:   aws.Int32(maxTokens),
			Temperature: aws.Float32(0.2),
		},
	})
	if err != nil {
		return "", Usage{}, err
	}

	var usage Usage
	if out.Usage != nil {
		usage.InputTokens = aws.ToInt32(out.Usage.InputTokens)
		usage.OutputTokens = aws.ToInt32(out.Usage.OutputTokens)
	}

	msg, ok := out.Output.(*types.ConverseOutputMemberMessage)
	if !ok {
		return "", usage, fmt.Errorf("unexpected output type %T", out.Output)
	}
	var text string
	for _, block := range msg.Value.Content {
		if t, ok := block.(*types.ContentBlockMemberText); ok {
			text += t.Value
		}
	}
	if text == "" {
		return "", usage, fmt.Errorf("model returned no text (stop reason: %s)", out.StopReason)
	}
	return text, usage, nil
}

func readOptional(path string) string {
	if path == "" {
		return ""
	}
	b, err := os.ReadFile(path)
	if err != nil {
		log.Printf("skipping %s: %v", path, err)
		return ""
	}
	return string(b)
}
