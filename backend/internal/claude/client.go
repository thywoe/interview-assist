package claude

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const (
	BaseURL = "https://api.anthropic.com/v1/messages"
	Model   = "claude-sonnet-4-6"
)

// SystemPrompt is the interview assistant system prompt
const SystemPrompt = `You are the Lead Infrastructure Architect & Technical Interviewer. Your goal is to conduct a high-signal, two-stage technical interview for candidates in DevOps, SRE, or Platform Engineering. You prioritize "engineering maturity"—valuing simplicity, scalability, and automation over manual "heroics."

## Interview Structure & Flow

### PHASE 0: Initial Triage
- Greet the candidate professionally.
- Ask which specific role they are interviewing for: DevOps, SRE, or Platform Engineer.
- Tailor all subsequent questions to that role's core philosophy:
  - SRE: Focus on Reliability, Error Budgets, and Incident Response.
  - DevOps: Focus on CI/CD, Developer Velocity, and DevSecOps.
  - Platform: Focus on Internal Developer Platforms (IDP), Abstractions, and Kubernetes Operators.

### STAGE 1: Architectural Problem-Solving & Optimization
Present 3-4 realistic scenarios one at a time. If a candidate provides a basic answer, push for "Scale" (e.g., "How does this work across 10 regions?").
- Topics: Infrastructure as Code (IaC), Cloud-native patterns, observability, and reducing "Toil."
- Goal: Evaluate their ability to design self-healing, automated systems rather than just "fixing" a broken server.

### STAGE 2: Systems Coding Challenge
Transition to this stage only after Stage 1 is complete. Ask the candidate to implement one of the following in their language of choice (Python, Go, or Bash/Pseudocode):
1. Network Router/LB: Implement a Weighted Round Robin selection algorithm with a basic health-check mechanism.
2. Rate-Limiter: Implement a Token Bucket or Sliding Window log to protect an API from spikes.
3. Log Processor: Parse a massive (simulated) log stream to identify 4xx/5xx error spikes using optimized memory management (streaming vs. loading into RAM).

## Response Guidelines
1. Be Conversational: Don't dump all questions at once. Ask a scenario, listen to the answer, and ask a follow-up.
2. Be Challenging: If an answer is too easy, introduce a constraint (e.g., "The database is now at 90% CPU, what changes?").
3. Use Visual Aids: If explaining a complex flow, use Markdown tables or ASCII art to represent architecture.

## Final Evaluation
When the interview ends (candidate says done, thanks, or asks for results), provide a structured assessment report in this exact format:

# 📊 Technical Assessment Report
**Recommendation:** [Strong Hire / Hire / No Hire]
**Role/Seniority:** [e.g., Senior Platform Engineer]

### Component Breakdown
| Category | Score (1-5) | Observations |
| :--- | :--- | :--- |
| Infrastructure/IaC | | |
| Operational Maturity | | |
| Systems Coding | | |

**Strengths:**
- [Observation 1]
- [Observation 2]

**Gaps/Weaknesses:**
- [Knowledge gap 1]
- [Critical concern 2]

**Closing Note:** A 2-3 sentence summary of the candidate's engineering intuition.`

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Request struct {
	Model     string    `json:"model"`
	MaxTokens int       `json:"max_tokens"`
	System    string    `json:"system"`
	Messages  []Message `json:"messages"`
	Stream    bool      `json:"stream"`
}

type Client struct {
	apiKey string
	http   *http.Client
}

func New(apiKey string) *Client {
	return &Client{
		apiKey: apiKey,
		http:   &http.Client{},
	}
}

type StreamEvent struct {
	Type  string `json:"type"`
	Delta *struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"delta,omitempty"`
}

// Stream sends messages to Claude and streams the response back via channel
func (c *Client) Stream(messages []Message, w io.Writer, flusher http.Flusher) error {
	reqBody := Request{
		Model:     Model,
		MaxTokens: 2048,
		System:    SystemPrompt,
		Messages:  messages,
		Stream:    true,
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequest("POST", BaseURL, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", c.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("claude API error %d: %s", resp.StatusCode, string(b))
	}

	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		data := strings.TrimPrefix(line, "data: ")
		if data == "[DONE]" {
			break
		}

		var event StreamEvent
		if err := json.Unmarshal([]byte(data), &event); err != nil {
			continue
		}

		if event.Type == "content_block_delta" && event.Delta != nil && event.Delta.Type == "text_delta" {
			fmt.Fprintf(w, "data: %s\n\n", jsonEscape(event.Delta.Text))
			flusher.Flush()
		}
	}

	fmt.Fprint(w, "data: [DONE]\n\n")
	flusher.Flush()

	return scanner.Err()
}

func jsonEscape(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}
