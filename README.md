# Markov Chain Text Generator
A Go-based Markov Chain text generator that takes an input text, learns the patterns of word sequences, and generates new text in the style of the original. Fully customizable and efficient for large text files.
---
## Features
- Dynamic text generation: Mimics the style of the input text.- Customizable parameters: Adjust the prefix length, maximum word count, and starting prefix.
- Error handling: Handles edge cases like invalid input, missing prefixes, or empty files.- CLI-based: Simple and intuitive command-line interface.
---
## Installation
1. Install Go (version 1.22.6 or higher).
2. Clone the repository:
```bash
git clone git@git.platform.alem.school:tzhakupo/markov-chain.git
```
3. Change into the project directory:
```bash
cd markovchain
```
4. Build the project:
```bash
go build -o markovchain .
```

## Usage
The program reads input text from stdin and generates text based on the Markov Chain algorithm.

### Basic Command
```bash
cat any_text.txt | ./markovchain
```

#### Default Settings:
- Prefix Length: 2
- Max Words: 100
- Starting Prefix: First two words of the input text
 
### Command-Line Options
| Flag       | Description                | Example | 
| ------------- |:------------------:| -----:| 
| -w <N>     | Maximum number of words to generate (1–10,000).    | -w 50 | 
| сp <PREFIX>     | Starting prefix (must exist in the input text). |   -p "Hello world" | 
| -l <N>  | Length of the prefix (1–5).         |    -l 3 | 
| --help  | Show usage information.         |    --help | 
 
## Examples
### Default Text Generation
```bash
cat book.txt | ./markovchain
```
Generates text with:
- Prefix length: 2
- Max words: 100
 
### Limit Word Count
```bash
cat book.txt | ./markovchain -w 50
```
Generates exactly 50 words.
 
### Specify a Starting Prefix
```bash
cat book.txt | ./markovchain -w 20 -p "Once upon"
```
Generates text starting with "Once upon."

### Adjust Prefix Length
```bash
cat book.txt | ./markovchain -w 30 -l 3
```
Uses a three-word prefix for more coherent text generation.
 
### Show Help Information
```bash
./markovchain --help
```
Displays:
```
Markov Chain text generator.

Usage:
  markovchain [-w <N>] [-p <S>] [-l <N>]
  markovchain --help

Options:
  --help  Show this screen.
  -w N    Number of maximum words
  -p S    Starting prefix
  -l N    Prefix length
```
 
## Error Handling
Scenario | Error Message
----- | -----
No input text | Error: no input text provided
Invalid prefix length (e.g., -1 or 6) | Error: invalid prefix length: must be 1–5
Invalid word count (e.g., -10) | Error: invalid max words: must be 1–10,000
Starting prefix not found | Error: starting prefix not found in text
Unsupported flag | Error: unrecognized flag '--unknown-flag'
 
## Testing
Run the following tests to validate the program:
 
#### 1.Basic Text Generation:

```bash
cat sample.txt | ./markovchain
```
 
#### 2.Custom Word Count:

```bash
cat sample.txt | ./markovchain -w 50
```
 
#### 3.Custom Prefix:

```bash
cat sample.txt | ./markovchain -w 20 -p "Custom prefix"
```
 
#### 4.Prefix Length:

```bash
cat sample.txt | ./markovchain -w 30 -l 3
```
 
#### 5.Help Information:

```bash
./markovchain --help
```