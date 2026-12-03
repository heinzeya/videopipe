<p align="center">
  <img src="./assets/logo.png" alt="VideoPipe" width="180">
</p>

<h1 align="center">VideoPipe</h1>

<p align="center">
  Declarative video processing workflows,
  powered by Go and FFmpeg.
</p>

<p align="center">
  <strong>Define. Process. Automate.</strong>
</p>

<p align="center">
  <img src="https://img.shields.io/github/stars/heinzeya/videopipe?style=flat-square">
  <img src="https://img.shields.io/github/license/heinzeya/videopipe?style=flat-square">
  <img src="https://img.shields.io/badge/Go-00ADD8?style=flat-square&logo=go&logoColor=white">
  <img src="https://img.shields.io/badge/FFmpeg-007808?style=flat-square&logo=ffmpeg&logoColor=white">
</p>

# VideoPipe

**Declarative video processing workflows, powered by Go and FFmpeg.**

VideoPipe is an open-source workflow engine for video processing and media automation. Define your pipelines using simple YAML configurations and execute them with concurrent processing, dependency management, automatic retries, and extensible processors.

Define once. Run anywhere.

## Why VideoPipe?

Building video processing infrastructure often involves complex FFmpeg commands, custom scripts, dependency management, and error handling.

VideoPipe simplifies these challenges by providing a declarative and reusable workflow engine.

Instead of writing and maintaining complicated shell scripts, describe what you want to accomplish and let VideoPipe manage the execution.

## Features

- Declarative YAML-based workflows
- Dependency-aware execution using Directed Acyclic Graphs (DAGs)
- Concurrent processing with configurable worker limits
- Automatic retries for failed steps
- Artifact passing between processing steps
- Context-aware cancellation
- Fail-fast execution
- Isolated execution workspaces
- Extensible processor architecture
- FFmpeg and FFprobe integration
- Workflow validation and dry-run execution
- Structured execution lifecycle events

## Quick Start

### Prerequisites

- Go 1.23 or later
- FFmpeg
- FFprobe

Install FFmpeg on macOS:

```bash
brew install ffmpeg
```

On Ubuntu or Debian:

```bash
sudo apt-get install ffmpeg
```

### Installation

```bash
git clone https://github.com/heinzeya/videopipe.git
cd videopipe

go mod tidy
go install ./cmd/videopipe
```

Verify the installation:

```bash
videopipe version
```

Alternatively, build from source:

```bash
go build -o bin/videopipe ./cmd/videopipe
```

## Your First Workflow

Create a file named `workflow.yaml`:

```yaml
name: prepare-video

input: ./input.mp4

steps:
  - id: inspect
    uses: video/inspect

  - id: compress
    uses: video/compress
    needs: [inspect]
    retries: 2
    with:
      crf: 23
      preset: fast

  - id: audio
    uses: audio/extract
    needs: [inspect]
    with:
      format: mp3

  - id: thumbnail
    uses: video/thumbnail
    needs: [compress]
    source: compress.video
    with:
      timestamp: "1"
      width: 320
```

Validate the workflow:

```bash
videopipe validate workflow.yaml
```

Preview the execution plan:

```bash
videopipe run workflow.yaml --dry-run
```

Execute the workflow:

```bash
videopipe run workflow.yaml --workers 4
```

## How It Works

```mermaid
flowchart TD
    A[Input Video] --> B[Inspect Video]
    B --> C[Compress Video]
    B --> D[Extract Audio]
    C --> E[Generate Thumbnail]
    D --> F[Workflow Result]
    E --> F
```

VideoPipe builds a dependency graph from the workflow configuration and automatically determines which steps can execute concurrently.

A step becomes executable as soon as all its dependencies have completed successfully.

In this example, video compression and audio extraction run concurrently. Thumbnail generation begins immediately after compression finishes.

## Available Processors

| Processor | Description | Output |
|---|---|---|
| `video/inspect` | Extract video metadata | Metadata |
| `video/compress` | Compress video using H.264 | MP4 |
| `video/thumbnail` | Generate a thumbnail | JPEG |
| `audio/extract` | Extract audio from video | MP3 / WAV |

List registered processors:

```bash
videopipe processors
```

### Video Compression

```yaml
- id: compress
  uses: video/compress
  with:
    codec: libx264
    crf: 23
    preset: medium
```

### Thumbnail Generation

```yaml
- id: thumbnail
  uses: video/thumbnail
  with:
    timestamp: "5"
    width: 320
```

### Audio Extraction

```yaml
- id: audio
  uses: audio/extract
  with:
    format: mp3
```

## Workflow Configuration

### Workflow Properties

| Property | Description | Required |
|---|---|---|
| `name` | Workflow name | Yes |
| `input` | Input video path | Yes |
| `description` | Workflow description | No |
| `version` | Workflow version | No |
| `steps` | List of processing steps | Yes |

### Step Properties

| Property | Description | Required |
|---|---|---|
| `id` | Unique step identifier | Yes |
| `uses` | Registered processor name | Yes |
| `name` | Human-readable step name | No |
| `needs` | Step dependencies | No |
| `source` | Input artifact reference | No |
| `with` | Processor parameters | No |
| `retries` | Additional retry attempts | No |

## Concurrent Execution

Control the maximum number of concurrent processing steps:

```bash
videopipe run workflow.yaml --workers 4
```

VideoPipe dynamically schedules ready steps according to their dependencies and available worker capacity.

Independent steps can execute concurrently without waiting for unrelated tasks to complete.

Worker limits control concurrent processing steps, not individual FFmpeg CPU threads.

## Artifact Passing

Pass the output of one processing step to another.

```yaml
steps:
  - id: compress
    uses: video/compress

  - id: thumbnail
    uses: video/thumbnail
    needs: [compress]
    source: compress.video
```

The thumbnail processor receives the compressed video instead of the original input.

Artifact references follow this convention:

```text
<step-id>.<artifact-name>
```

Use `source: input` to explicitly select the original workflow input.

## Automatic Retries

Configure retries for individual processing steps:

```yaml
- id: compress
  uses: video/compress
  retries: 3
```

Each retry uses an isolated workspace to prevent partially generated files from interfering with subsequent attempts.

Dependent steps execute only after their dependencies succeed.

## Execution Isolation

Every workflow execution creates a unique workspace.

```text
output/
└── run-123456/
    ├── compress/
    │   └── attempt-1/
    │       └── compressed.mp4
    ├── audio/
    │   └── attempt-1/
    │       └── audio.mp3
    └── thumbnail/
        └── attempt-1/
            └── thumbnail.jpg
```

This prevents concurrent workflow executions from overwriting each other's artifacts.

## CLI Reference

| Command | Description |
|---|---|
| `videopipe run` | Execute a workflow |
| `videopipe validate` | Validate a workflow |
| `videopipe inspect` | Inspect video metadata |
| `videopipe processors` | List registered processors |
| `videopipe process` | Execute an individual processor |
| `videopipe version` | Display version information |
| `videopipe --help` | Display available commands |

### Run Options

```bash
videopipe run workflow.yaml \
  --workers 4 \
  --output ./output \
  --verbose
```

| Flag | Description | Default |
|---|---|---|
| `--workers`, `-w` | Maximum concurrent steps | 4 |
| `--output`, `-o` | Output directory | ./output |
| `--dry-run` | Preview execution plan | false |
| `--verbose`, `-v` | Enable detailed output | false |

### Inspect a Video

```bash
videopipe inspect input.mp4
```

### Process a Video Directly

Execute an individual processor without defining a workflow:

```bash
videopipe process video/compress input.mp4 \
  -o output/compress \
  --params '{"crf":23,"preset":"fast"}'
```

## Architecture

```mermaid
flowchart TD
    CLI[Cobra CLI] --> Parser[Workflow Parser]
    Parser --> DAG[DAG Validation]
    DAG --> Engine[Execution Engine]
    Engine --> Scheduler[Dependency Scheduler]

    Scheduler --> W1[Worker 1]
    Scheduler --> W2[Worker 2]
    Scheduler --> W3[Worker N]

    W1 --> Registry[Processor Registry]
    W2 --> Registry
    W3 --> Registry

    Registry --> Video[Video Processors]
    Registry --> Audio[Audio Processors]

    Video --> FFmpeg[FFmpeg / FFprobe]
    Audio --> FFmpeg

    FFmpeg --> Artifacts[Output Artifacts]
```

### Design Principles

- **Declarative:** Define workflows rather than imperative processing scripts.
- **Concurrent:** Execute independent operations in parallel.
- **Extensible:** Add processors without modifying the execution engine.
- **Modular:** Separate workflow orchestration from media processing.
- **Reliable:** Handle failures, retries, and cancellation.
- **Self-hosted:** Run workflows on your own infrastructure.

## Project Structure

```text
videopipe/
├── cmd/
│   └── videopipe/
├── internal/
│   ├── cli/
│   ├── workflow/
│   ├── engine/
│   ├── ffmpeg/
│   └── processor/
│       ├── video/
│       ├── audio/
│       └── params/
├── pkg/
│   └── plugin/
├── examples/
├── go.mod
├── go.sum
├── Makefile
├── LICENSE
└── README.md
```

## Extending VideoPipe

Processors implement a common Go interface:

```go
type Processor interface {
    Name() string

    Validate(params map[string]any) error

    Execute(
        ctx context.Context,
        input Input,
        params map[string]any,
    ) (Result, error)
}
```

This allows developers to implement custom video, audio, storage, and AI processing operations.

Custom processors can be registered with the processor registry and referenced by name in YAML workflows.

The current implementation supports statically registered Go processors.

## Use Cases

VideoPipe is designed for developers building:

- Video streaming platforms
- E-learning applications
- AI-powered video analysis
- Digital signage systems
- Social media applications
- Media publishing platforms
- Automated video processing services
- Batch media conversion tools
- User-generated video platforms
- Internal media automation pipelines

## VideoPipe vs. FFmpeg

VideoPipe does not replace FFmpeg. It orchestrates FFmpeg and other processing tools.

| Capability | FFmpeg alone | VideoPipe |
|---|---|---|
| Video encoding | Yes | Via FFmpeg |
| Video compression | Yes | Via FFmpeg |
| Declarative workflows | Custom scripts | Built-in |
| Dependency management | Custom scripts | Built-in |
| Concurrent workflow scheduling | Custom implementation | Built-in |
| Automatic retries | Custom implementation | Built-in |
| Artifact passing | Custom implementation | Built-in |
| Workflow validation | Custom implementation | Built-in |
| Extensible processor registry | No equivalent | Built-in |

FFmpeg is the media processing engine. VideoPipe is the workflow orchestration engine.

## Development

Generate a sample video for local testing:

```bash
ffmpeg \
  -f lavfi \
  -i testsrc2=size=640x360:rate=25 \
  -f lavfi \
  -i sine=frequency=440 \
  -t 5 \
  -c:v libx264 \
  -c:a aac \
  input.mp4
```

Run tests:

```bash
go test ./... -v
```

Run the race detector:

```bash
go test -race ./...
```

Check code coverage:

```bash
go test ./... -cover
```

Run static analysis:

```bash
go vet ./...
```

## Roadmap

### Phase 1 — Foundation

- [x] Cobra CLI
- [x] YAML workflow parser
- [x] Workflow validation
- [x] DAG dependency management
- [x] Dry-run execution

### Phase 2 — Media Processing

- [x] FFmpeg runner
- [x] FFprobe integration
- [x] Processor registry
- [x] Video compression
- [x] Thumbnail generation
- [x] Audio extraction
- [ ] HLS generation
- [ ] Video resizing and trimming
- [ ] Watermarking
- [ ] Subtitle processing

### Phase 3 — Execution Engine

- [x] Concurrent execution
- [x] Dependency-aware scheduling
- [x] Configurable worker limits
- [x] Automatic retries
- [x] Artifact passing
- [x] Context cancellation
- [x] Execution lifecycle events

### Phase 4 — Production Readiness

- [ ] SQLite persistence
- [ ] Workflow execution history
- [ ] Crash recovery and resume
- [ ] Artifact caching
- [ ] S3-compatible storage
- [ ] Terminal dashboard
- [ ] Webhook notifications

### Phase 5 — Distributed Processing

- [ ] REST API
- [ ] Distributed job queue
- [ ] Remote workers
- [ ] Go SDK
- [ ] Web dashboard
- [ ] Prometheus metrics
- [ ] GPU-aware scheduling

### Phase 6 — AI Workflows

- [ ] Audio transcription
- [ ] Automatic subtitle generation
- [ ] Scene detection
- [ ] Object detection
- [ ] Video summarization
- [ ] AI processor integrations

## Project Status

VideoPipe is under active development.

The current implementation focuses on local workflow execution and media processing. Distributed execution, persistent workflow recovery, external plugin loading, and AI integrations are planned features.

## Contributing

Contributions are welcome.

You can help by:

- Reporting bugs
- Suggesting new processors
- Improving documentation
- Adding workflow examples
- Improving test coverage
- Implementing roadmap features

Open an issue to discuss significant changes before submitting a pull request.

## Acknowledgements

VideoPipe is built on top of excellent open-source technologies:

- Go
- FFmpeg
- Cobra

## Support

If you find VideoPipe useful, consider giving the repository a star and sharing it with other developers.

## License

See the LICENSE file for licensing information.

---

**VideoPipe — Define. Process. Automate.**