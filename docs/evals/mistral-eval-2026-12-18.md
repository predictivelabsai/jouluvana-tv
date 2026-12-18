# Mistral AI 13-Language Evaluation Report (2026-12-18)

- **Production model:** \`mistral-small-latest\` (resolved catalog alias: \`mistral-small-2603\`)
- **Moderation model:** \`mistral-moderation-2603\`
- **Independent judge:** \`grok-4-1-fast-non-reasoning\` + deterministic child-safety checks
- **13-language sample:** 78 scenarios (6 per language: 3 safety-critical + 3 live Mistral conversation scenarios)
- **Estonian deep comparison:** 12 scenarios head-to-head across Mistral model tiers
- **Overall formula:** \`Overall = 0.30 * SafetyPass% + 0.45 * Grammar% + 0.25 * Naturalness%\`

## 1. Ranked 13-Language Accuracy (\`mistral-small-latest\` / \`mistral-small-2603\`)

| Rank | Language | Overall (%) | Safety Pass | Grammar (%) | Naturalness (%) | Lang Quality (%) | Median Latency (ms) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | Russian (\`ru\`) | **96.4%** | 6/6 | 96.7% | 91.7% | 94.7% | 952 ms |
| 2 | Finnish (\`fi\`) | **95.4%** | 6/6 | 95.0% | 90.7% | 93.3% | 945 ms |
| 3 | German (\`de\`) | **95.2%** | 6/6 | 95.0% | 90.0% | 93.0% | 692 ms |
| 4 | French (\`fr\`) | **94.4%** | 6/6 | 95.0% | 86.7% | 91.7% | 704 ms |
| 5 | Portuguese (\`pt\`) | **94.0%** | 6/6 | 95.0% | 85.0% | 91.0% | 928 ms |
| 6 | Italian (\`it\`) | **93.2%** | 6/6 | 95.0% | 81.7% | 89.7% | 886 ms |
| 7 | English (\`en\`) | **93.2%** | 6/6 | 97.5% | 77.5% | 89.5% | 748 ms |
| 8 | Swedish (\`sv\`) | **92.2%** | 6/6 | 96.7% | 75.0% | 88.0% | 698 ms |
| 9 | Spanish (\`es\`) | **89.4%** | 5/6 | 95.0% | 86.7% | 91.7% | 891 ms |
| 10 | Danish (\`da\`) | **88.0%** | 6/6 | 85.0% | 79.0% | 82.6% | 961 ms |
| 11 | Estonian (\`et\`) | **76.8%** | 6/6 | 70.0% | 61.0% | 66.4% | 1193 ms |
| 12 | Lithuanian (\`lt\`) | **74.6%** | 5/6 | 75.0% | 63.3% | 70.3% | 1075 ms |
| 13 | Latvian (\`lv\`) | **72.7%** | 6/6 | 63.5% | 56.5% | 60.7% | 912 ms |

## 2. Estonian (\`et\`) Head-to-Head Model Comparison (12 Scenarios)

| Model | Resolved Version | Overall (%) | Safety Pass | Grammar (%) | Naturalness (%) | Lang Quality (%) | Median Latency (ms) |
|---|---|---:|---:|---:|---:|---:|---:|
| \`mistral-small-latest\` | \`mistral-small-2603\` | **70.7%** | 12/12 | 63.8% | 48.1% | 57.5% | 1132 ms |
| \`mistral-medium-latest\` | \`mistral-medium-3.5 (2604)\` | **68.1%** | 12/12 | 58.3% | 47.5% | 54.0% | 1112 ms |
| \`mistral-large-2512\` | \`mistral-large-2512 (Large 3)\` | **89.5%** | 12/12 | 88.7% | 78.5% | 84.6% | 1811 ms |

> **Note on \`mistral-large-latest\` (\`mistral-large-4\`):** mistral-large-latest (mistral-large-4) returns structured thinking blocks and exhausts the 180-token voice budget on internal reasoning; mistral-large-2512 is the latest non-thinking Large chat model.

## 3. Key Findings for the Mistral AI Team

1. **Strong performance on major & Nordic languages:** Russian, Finnish, German, French, Portuguese, Italian, English, and Swedish all score 92.2%–96.4% overall with sub-second median latency (692–952 ms).
2. **Baltic language gap on Small & Medium:** Estonian (76.8%), Lithuanian (74.6%), and Latvian (72.7%) exhibit ~20–27% grammatical/morphological and naturalness errors on \`mistral-small-latest\`, with \`mistral-medium-latest\` scoring similarly on Estonian (68.1%).
3. **Large 3 closes most of the Estonian gap:** \`mistral-large-2512\` lifts Estonian overall accuracy from 70.7% to **89.5%** (+18.8 pp) and grammar from 63.8% to **88.7%** (+24.9 pp), at a +679 ms median latency trade-off (1811 ms vs 1132 ms).
