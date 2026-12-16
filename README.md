# Ictio

Ictio is a command-line tool for checking model responses against answers you
provide. A TOML file defines one or more prompts, their expected answers, the
model endpoint to query, and (optionally) a separate decision-model endpoint.
Ictio sends each prompt to the model under test, displays its response and
generation metrics, then asks the decision model to assess the response.

The name **Ictio** comes from the Spanish word *ictiosaurio*, meaning
ichthyosaur, an extinct marine reptile.

## What the check means

The decision model compares a generated response with the prompt and the
expected answer in your TOML file. It reports:

- **Correctness**: whether the response answers the prompt according to the
  expected answer.
- **Familiarity**: whether the response is relevant and shows understanding
  of the subject, separately from whether it is correct.
- **Requires human**: whether the decision model recommends human review.

This is a model-based assessment, not proof that an answer is true. Its
reliability depends on the quality of your expected answers and decision model.
For factual checks, write specific expected answers, review uncertain results,
and do not treat a “Yes” verdict as a guarantee against hallucinations. The
reported verdicts are informational: a “No” result does not by itself make the
command fail or return a failing exit status.

## Requirements

- Go **1.27.4** or newer.
- A model service with a chat-completions-compatible endpoint for the model
  under test.
- To assess answers, a decision service compatible with one of the formats
  described below.

## Build and run

From the project directory:

```sh
go build -o ictio-cli .
./ictio-cli test test.toml
```

Or run directly without creating a binary:

```sh
go run . test test.toml
```

The command is also available as `t`:

```sh
./ictio-cli t test.toml
```

Use `go run . --help` or `./ictio-cli --help` to see help. The compiled
executable is named according to the `-o` value; the CLI's help text currently
uses the name `jrx`.

## Create a TOML test file

Create a file such as `my-checks.toml`. The top-level settings apply to every
prompt in the file; each `[prompts.<name>]` section defines one test case.

```toml
# Model being tested
model = "your-generation-model"
url = "http://localhost:11434/v1/chat/completions"

# Optional for local services; use a real secret for hosted services.
api_key = "YOUR_GENERATION_API_KEY"

# Generation settings
temperature = 0.0
top_p = 0.9
max_tokens = 512
seed = 42
stop = ["<|im_end|>"]

# Decision model and endpoint
system_one_model = "your-decision-model"
system_one_model_url = "http://localhost:11434/api/chat"
# Optional; sent as a Bearer token when set.
system_one_model_api_key = "YOUR_DECISION_API_KEY"

[prompts.capital]
prompt = "What is the capital of Japan?"
expected_answer = "Tokyo is the capital of Japan."

[prompts.no-invention]
prompt = "Which planet is known as the Red Planet?"
expected_answer = "Mars is known as the Red Planet."
```

Run the file with:

```sh
go run . test my-checks.toml
```

### TOML settings

| Setting | Purpose |
| --- | --- |
| `model` | Name of the model being tested. |
| `url` | Chat-completions endpoint for the model being tested. |
| `api_key` | Optional Bearer token for the generation endpoint. |
| `temperature`, `top_p` | Generation sampling settings. |
| `max_tokens` | Maximum number of generated tokens requested. |
| `seed` | Seed sent with the generation request. |
| `stop` | Optional list of stop strings. |
| `system_one_model` | Decision model name. If omitted, `model` is used as the decision model name. |
| `system_one_model_url` | Decision endpoint. Set this to enable answer assessment. |
| `system_one_model_api_key` | Optional Bearer token for the decision endpoint. |
| `[prompts.<name>].prompt` | Prompt sent to the model under test. |
| `[prompts.<name>].expected_answer` | Reference answer used by the decision model. |

Each prompt section needs a distinct name. Add as many `[prompts.<name>]`
sections as needed; all use the same model endpoints and generation settings.
For meaningful correctness assessments, make each expected answer clear,
specific, and relevant to its prompt. The decision model assesses meaning, not
exact wording.

### Endpoint compatibility

The generation endpoint should accept a chat-completions-style JSON request
with a user message and streamed response. The tool also accepts a non-streamed
chat-completions response when no stream chunks are received. The generation
API key, if supplied, is sent as `Authorization: Bearer <key>`.

For the decision endpoint, Ictio supports:

- A structured decision service whose URL path ends in `/systemone` or
  `/decide`. It receives the model name, prompt, expected answer, and generated
  response, and must return numeric `noul` answers for `correctness`,
  `familiarity`, and `requires_human`.
- An OpenAI-compatible chat-completions endpoint, which must return a JSON
  object in the assistant message content with numeric
  `correctness_probability`, `familiarity_probability`, and
  `requires_human_probability` values from `0` to `1`.
- An Ollama chat endpoint at `/api/chat`, which must return the same JSON
  probabilities in `message.content`.

For probability-based responses, values at or above `0.5` are displayed as
“Yes”; values below `0.5` are displayed as “No”. A decision endpoint and model
are required for assessments. If `system_one_model` is blank, `model` supplies
the decision model name.

## Reading the output

For each prompt, Ictio prints the generated response and generation metrics
(model, reported token count, time to first token, generation speed, and total
latency). If the decision endpoint is configured, it also prints the decision
and probability for correctness, familiarity, and human review.

The probability is the decision model's estimate, not a calibrated guarantee.
Use human review for important or ambiguous answers, and remember that a
decision model can also be wrong.

## Keep credentials private

Treat TOML files containing API keys as secrets. Do not commit real keys to
version control or share them in logs. The values in the examples above are
placeholders; replace them with credentials appropriate for your own service,
or omit the key settings when authentication is not needed.
