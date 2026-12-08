// Package card рисует HTML-карточку отчёта о сборке.
package card

import (
	"fmt"
	"html/template"
	"io"
	"math"

	"github.com/Polsky75/vyshbuild/internal/model"
)

// Write рисует карточку отчёта в w.
func Write(w io.Writer, report model.BuildReport) error {
	return cardTemplate.Execute(w, report)
}

var cardTemplate = template.Must(template.New("card").Funcs(template.FuncMap{
	"buildLabel": buildLabel,
	"checkLabel": checkLabel,
	"checkClass": checkClass,
	"percent":    percent,
	"shortHash":  shortHash,
	"size":       size,
}).Parse(`<!doctype html>
<html lang="ru">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Отчёт {{.ID}}</title>
<style>
  body { margin: 0; padding: 32px 16px; font: 15px/1.5 -apple-system, "Segoe UI", Roboto, sans-serif; background: #f4f5f7; color: #1f2328; }
  .card { max-width: 640px; margin: 0 auto; background: #fff; border-radius: 12px; box-shadow: 0 2px 12px rgba(0,0,0,.08); overflow: hidden; }
  .head { padding: 24px; color: #fff; }
  .head.passed { background: #2e7d32; }
  .head.failed { background: #c62828; }
  .head h1 { margin: 6px 0 0; font-size: 22px; }
  .head p { margin: 4px 0 0; opacity: .9; }
  .badge { display: inline-block; padding: 2px 10px; border-radius: 999px; background: rgba(255,255,255,.2); font-size: 13px; letter-spacing: .04em; text-transform: uppercase; }
  .score { padding: 20px 24px 0; font-size: 34px; font-weight: 600; }
  .score span { font-size: 15px; font-weight: 400; color: #57606a; }
  table { width: 100%; border-collapse: collapse; margin-top: 16px; }
  th, td { text-align: left; padding: 10px 24px; border-top: 1px solid #eaecef; font-size: 14px; vertical-align: top; }
  th { color: #57606a; font-weight: 500; }
  td.status { white-space: nowrap; }
  .ok { color: #2e7d32; }
  .warn { color: #9a6700; }
  .bad { color: #c62828; }
  footer { padding: 16px 24px 24px; color: #57606a; font-size: 12px; word-break: break-all; }
</style>
</head>
<body>
<main class="card">
  <header class="head {{.Status}}">
    <span class="badge">{{buildLabel .Status}}</span>
    <h1>{{.Student}}</h1>
    <p>Задание {{.AssignmentID}} · {{.CreatedAt.Format "02.01.2006 15:04"}}</p>
  </header>
  <div class="score">{{percent .Score}}<span> из 100</span></div>
  <table>
    <thead><tr><th>Проверка</th><th>Статус</th><th>Детали</th></tr></thead>
    <tbody>
    {{range .Checks}}
      <tr>
        <td>{{.Name}}</td>
        <td class="status {{checkClass .Status}}">{{checkLabel .Status}}</td>
        <td>{{.Details}}</td>
      </tr>
    {{end}}
    </tbody>
  </table>
  <footer>
    Файл {{.Artifact.Name}} · {{size .Artifact.Size}} · sha256 {{shortHash .Artifact.SHA256}}<br>
    Отчёт {{.ID}} · сдача {{.SubmissionID}}
  </footer>
</main>
</body>
</html>
`))

// buildLabel переводит статус отчёта в человеческое слово.
func buildLabel(status string) string {
	if status == model.BuildPassed {
		return "Собран"
	}
	return "Не собран"
}

// checkLabel переводит статус проверки в человеческое слово.
func checkLabel(status string) string {
	switch status {
	case model.CheckPassed:
		return "пройдено"
	case model.CheckWarning:
		return "предупреждение"
	default:
		return "провалено"
	}
}

// checkClass возвращает CSS-класс для статуса проверки.
func checkClass(status string) string {
	switch status {
	case model.CheckPassed:
		return "ok"
	case model.CheckWarning:
		return "warn"
	default:
		return "bad"
	}
}

// percent переводит долю в целые проценты.
func percent(score float64) int {
	return int(math.Round(score * 100))
}

// shortHash сокращает хеш до первых двенадцати символов.
func shortHash(hash string) string {
	if len(hash) > 12 {
		return hash[:12]
	}
	return hash
}

// size переводит байты в человекочитаемый вид.
func size(bytes int64) string {
	const unit = 1024
	switch {
	case bytes < unit:
		return fmt.Sprintf("%d Б", bytes)
	case bytes < unit*unit:
		return fmt.Sprintf("%.1f КБ", float64(bytes)/unit)
	default:
		return fmt.Sprintf("%.1f МБ", float64(bytes)/(unit*unit))
	}
}
