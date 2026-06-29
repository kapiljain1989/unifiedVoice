package provider

import "fmt"

func buildEnrichmentPrompt(text string, maxSummaryWords int) string {
	if maxSummaryWords <= 0 {
		maxSummaryWords = 150
	}

	return fmt.Sprintf(`Analyze the following transcript and provide a structured analysis in JSON format.

Return ONLY a valid JSON object with these exact fields:
{
  "summary": "A concise summary of the transcript in %d words or fewer",
  "entities": [{"text": "entity name", "type": "person|organization|location|date|product|event", "count": 1}],
  "action_items": ["action item 1", "action item 2"],
  "sentiment": "positive|negative|neutral|mixed"
}

Rules:
- summary: Capture the key points and main topics discussed
- entities: Extract named entities (people, organizations, locations, dates, products, events). Include count of mentions
- action_items: Extract any tasks, follow-ups, or commitments mentioned. Return empty array if none
- sentiment: Overall sentiment of the conversation (positive, negative, neutral, or mixed)
- Return ONLY valid JSON, no markdown formatting, no code blocks

Transcript:
%s`, maxSummaryWords, text)
}
