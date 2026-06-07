```markdown
# ASCII Art Custom Alignment Tool

A command-line utility built in Go that transforms standard text strings into stylized, large-scale graphical banner characters. This version implements advanced visual positioning features across standard input, allowing dynamic terminal window parsing and structured formatting alignments.

## Key Features

* **Dynamic Terminal Layout Parsing:** Uses `stty size` syscall streams to map precise terminal grid matrix widths dynamically.
* **Four Alignment Profiles:** Fully supports `--align=left`, `--align=right`, `--align=center`, and `--align=justify` layouts.
* **Algorithmic Justification Grid:** Distributes variable block spaces across word arrays while gracefully handling layout overflows.

## Project Structure

* `main.go`: Application entry point, command validation pipelines, and runtime parsing configurations.
* `getTerminalWidth.go`: Runs environmental terminal inquiries directly against the active shell configuration context.
* `applyAlign.go`: Processes mathematical block transformations for Left, Right, and Centered layout strings.
* `justifyASCII.go`: Breaks down raw words and uses integer division matrix scaling to apply wall-to-wall text padding alignment.
* `printASCII.go`: Orchestrates row-by-row rendering loops of individual character font blocks.
* `getCharacterRow.go`: Isolates and extracts raw character row slices from the font templates.
* `readFile.go`: Manages font asset ingestion using a sequential line scanner framework.
* `main_test.go`: Contains the unit testing framework to validate calculations and edge cases.
* `banners/`: Directory containing the ASCII character template files (e.g., `standard.txt`, `shadow.txt`, `thinkertoy`).

---

## How It Works

### The Justification Algorithm
When using `--align=justify`, the tool separates the textual string into separate words, isolating individual graphic character components. It computes the space deficit using the following formula:

$$\text{Total Spaces Available} = \text{Terminal Grid Target Columns} - \text{Total Rendered Graphic Characters Width}$$

Any uneven trailing modulo column balances are intelligently injected index-by-index across the left-most intervals to keep the visual representation balanced.

---

## Usage Instructions

The program requires an alignment argument flag, followed by a raw string input parameter and an optional font file template style selector.

```bash
go run . --align=<type> "[STRING]" [BANNER]

```

### Examples

#### Center Alignment

```bash
go run . --align=center "hello" standard

```

#### Left Alignment

```bash
go run . --align=left "Hello There" standard

```

#### Wall-to-Wall Justification

```bash
go run . --align=justify "how are you" shadow

```

## Running the Verification Suite

Unit tests validate the layout transformations and mathematical boundaries without calling live hardware syscall interfaces.

```bash
go test -v 

```

---

## Authors

* **Daniel Sunday** - [@dasunday]
* **Williams Atubu** - [@watubu]
* **Raymond Gaius** - [@rgaius]

```
