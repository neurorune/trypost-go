package app

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
)

// mediaLibraryPage is a small server-rendered page for putting files on the
// server when a chat client cannot attach them to an MCP tool call. The browser
// uploads the bytes directly, then an agent can find them with list-media.
func (s *Server) mediaLibraryPage(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	sess := sessionFrom(r.Context())
	csrf := ""
	if sess != nil {
		csrf = sess.CSRF
	}
	rows, err := s.db.Query(r.Context(),
		`SELECT path, original_filename, mime_type, size, COALESCE(meta,''), COALESCE(created_at,'')
		 FROM medias WHERE workspace_id = ? AND collection = 'uploads'
		 ORDER BY created_at DESC LIMIT 60`, ws.ID)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	defer rows.Close()
	items := []mediaLibraryItem{}
	for rows.Next() {
		var it mediaLibraryItem
		var meta string
		if rows.Scan(&it.Path, &it.Name, &it.MimeType, &it.Size, &meta, &it.Created) != nil {
			continue
		}
		it.URL = mediaURL(it.Path)
		if meta != "" {
			var m struct {
				Width  int `json:"width"`
				Height int `json:"height"`
			}
			if json.Unmarshal([]byte(meta), &m) == nil && m.Width > 0 && m.Height > 0 {
				it.Dims = fmt.Sprintf("%d×%d", m.Width, m.Height)
			}
		}
		items = append(items, it)
	}
	data := struct {
		Workspace string
		CSRF      string
		Items     []mediaLibraryItem
	}{
		Workspace: ws.Name,
		CSRF:      csrf,
		Items:     items,
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = mediaLibraryTemplate.Execute(w, data)
}

type mediaLibraryItem struct {
	Name     string
	Path     string
	URL      string
	MimeType string
	Size     int64
	Dims     string
	Created  string
}

var mediaLibraryTemplate = template.Must(template.New("media-library").Funcs(template.FuncMap{
	"size": func(n int64) string {
		switch {
		case n >= 1<<20:
			return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
		case n >= 1<<10:
			return fmt.Sprintf("%.0f KB", float64(n)/(1<<10))
		}
		return fmt.Sprintf("%d B", n)
	},
}).Parse(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="csrf-token" content="{{.CSRF}}">
<title>Media · {{.Workspace}}</title>
<style>
  :root { color-scheme: light dark; }
  body { font: 15px/1.5 system-ui, sans-serif; margin: 0; padding: 32px; max-width: 880px; }
  h1 { font-size: 20px; margin: 0 0 4px; }
  p.hint { color: #777; margin: 0 0 24px; }
  #drop { border: 2px dashed #999; border-radius: 12px; padding: 28px; text-align: center; cursor: pointer; }
  #drop.over { border-color: #4c8bf5; background: rgba(76,139,245,.08); }
  #status { min-height: 24px; margin-top: 12px; color: #777; }
  ul { list-style: none; padding: 0; margin: 28px 0 0; }
  li { display: flex; gap: 12px; align-items: center; padding: 10px 0; border-top: 1px solid rgba(128,128,128,.25); }
  img.thumb { width: 56px; height: 56px; object-fit: cover; border-radius: 8px; background: rgba(128,128,128,.15); }
  .meta { flex: 1; min-width: 0; }
  .name { font-weight: 600; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .sub { color: #777; font-size: 13px; }
  code { font-size: 12px; word-break: break-all; }
  button { font: inherit; padding: 4px 10px; border-radius: 6px; border: 1px solid #999; background: transparent; cursor: pointer; }
</style>
</head>
<body>
<h1>Media library</h1>
<p class="hint">Drop a file here. It is stored on the server, and your AI can attach it with <code>list-media</code> — no base64 needed.</p>
<label id="drop" for="file">
  <strong>Choose a file</strong> or drag it here<br>
  <span class="sub">Images up to 10 MB, videos up to 1 GB</span>
  <input id="file" type="file" accept="image/*,video/*" multiple hidden>
</label>
<div id="status"></div>
<ul>
{{range .Items}}
  <li>
    {{if eq .MimeType "image/png"}}<img class="thumb" src="{{.URL}}" alt="">
    {{else if eq .MimeType "image/jpeg"}}<img class="thumb" src="{{.URL}}" alt="">
    {{else if eq .MimeType "image/gif"}}<img class="thumb" src="{{.URL}}" alt="">
    {{else if eq .MimeType "image/webp"}}<img class="thumb" src="{{.URL}}" alt="">
    {{end}}
    <div class="meta">
      <div class="name">{{.Name}}</div>
      <div class="sub">{{size .Size}}{{if .Dims}} · {{.Dims}}{{end}} · {{.Created}}</div>
      <code>{{.Path}}</code>
    </div>
  </li>
{{else}}
  <li class="sub">Nothing uploaded yet.</li>
{{end}}
</ul>
<script>
const csrf = document.querySelector('meta[name="csrf-token"]').content;
const status = document.getElementById('status');
const drop = document.getElementById('drop');
const input = document.getElementById('file');

async function upload(file) {
  const uploadId = crypto.randomUUID();
  const chunkSize = 8 * 1024 * 1024;
  status.textContent = 'Uploading ' + file.name + '…';
  for (let start = 0; start < file.size; start += chunkSize) {
    const end = Math.min(start + chunkSize, file.size);
    const res = await fetch('/api/v1/uploads', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/octet-stream',
        'Content-Range': 'bytes ' + start + '-' + (end - 1) + '/' + file.size,
        'X-File-Name': encodeURIComponent(file.name),
        'X-Upload-Id': uploadId,
        'X-CSRF-TOKEN': csrf,
        'X-Requested-With': 'XMLHttpRequest',
        'Accept': 'application/json'
      },
      body: file.slice(start, end)
    });
    const data = await res.json().catch(() => ({}));
    if (!res.ok) throw new Error(data.message || ('upload failed: HTTP ' + res.status));
    if (data.done) return data;
  }
  throw new Error('upload did not finish');
}

async function handle(files) {
  for (const file of files) {
    try {
      await upload(file);
    } catch (err) {
      status.textContent = file.name + ': ' + err.message;
      return;
    }
  }
  location.reload();
}

input.addEventListener('change', () => input.files.length && handle(input.files));
['dragenter', 'dragover'].forEach((e) => drop.addEventListener(e, (ev) => {
  ev.preventDefault(); drop.classList.add('over');
}));
['dragleave', 'drop'].forEach((e) => drop.addEventListener(e, (ev) => {
  ev.preventDefault(); drop.classList.remove('over');
}));
drop.addEventListener('drop', (ev) => ev.dataTransfer.files.length && handle(ev.dataTransfer.files));
</script>
</body>
</html>`))
