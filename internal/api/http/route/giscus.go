package route

import (
	"fmt"
	"html/template"

	"reservation-backend/internal/config"
)

func buildGiscusStyle() template.CSS {
	return template.CSS(`
#giscus-discussions-wrapper {
	max-width: 1460px;
	margin: 40px auto 80px auto;
	padding: 32px;
	background: #ffffff;
	border: 1px solid #e1e4e8;
	border-radius: 12px;
	box-shadow: 0 4px 16px rgba(0,0,0,0.06);
	font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, Helvetica, Arial, sans-serif;
}
.giscus-header {
	display: flex;
	align-items: center;
	justify-content: space-between;
	border-bottom: 1px solid #eaecef;
	padding-bottom: 16px;
	margin-bottom: 24px;
}
.giscus-title {
	font-size: 20px;
	font-weight: 600;
	color: #24292e;
	display: flex;
	align-items: center;
	gap: 10px;
	margin: 0;
}
.giscus-badge {
	font-size: 12px;
	font-weight: 500;
	background-color: #f1f8ff;
	color: #0366d6;
	border: 1px solid #c8e1ff;
	padding: 4px 10px;
	border-radius: 20px;
}
.giscus-desc {
	margin: 8px 0 0 0;
	color: #586069;
	font-size: 14px;
	line-height: 1.5;
}
.giscus-guide {
	background-color: #f6f8fa;
	border: 1px solid #d0d7de;
	border-radius: 8px;
	padding: 16px 20px;
	margin-bottom: 20px;
	font-size: 13px;
	color: #24292e;
}
.giscus-guide summary {
	font-weight: 600;
	cursor: pointer;
	color: #0969da;
}
.giscus-guide code {
	background-color: #eaecef;
	padding: 2px 6px;
	border-radius: 4px;
	font-family: monospace;
}
`)
}

func buildGiscusScript(giscus config.GiscusConfig) template.JS {
	repo := giscus.Repo
	if repo == "" {
		repo = "WaritDev/reservation-backend"
	}
	repoID := giscus.RepoID
	category := giscus.Category
	if category == "" {
		category = "General"
	}
	categoryID := giscus.CategoryID
	mapping := giscus.Mapping
	if mapping == "" {
		mapping = "pathname"
	}
	strict := giscus.Strict
	if strict == "" {
		strict = "0"
	}
	reactions := giscus.ReactionsEnabled
	if reactions == "" {
		reactions = "1"
	}
	emitMetadata := giscus.EmitMetadata
	if emitMetadata == "" {
		emitMetadata = "0"
	}
	inputPosition := giscus.InputPosition
	if inputPosition == "" {
		inputPosition = "bottom"
	}
	theme := giscus.Theme
	if theme == "" {
		theme = "preferred_color_scheme"
	}
	lang := giscus.Lang
	if lang == "" {
		lang = "en"
	}

	var guideHTML string
	if repoID == "" || categoryID == "" {
		guideHTML = `<details class="giscus-guide" open>` +
			`<summary>💡 Setup Guide: How to enable GitHub Discussions & configure Giscus for this repository</summary>` +
			`<div style="margin-top:10px; line-height: 1.7;">` +
			`1. Enable <strong>Discussions</strong>: <a href="https://github.com/` + repo + `/settings" target="_blank" style="color:#0969da; text-decoration: underline;">GitHub Repo Settings &rarr; Features &rarr; Enable Discussions</a><br>` +
			`2. Install the <strong>Giscus GitHub App</strong>: <a href="https://github.com/apps/giscus" target="_blank" style="color:#0969da; text-decoration: underline;">https://github.com/apps/giscus</a> (Select Repository: <code>` + repo + `</code>)<br>` +
			`3. Visit <a href="https://giscus.app" target="_blank" style="color:#0969da; text-decoration: underline;">https://giscus.app</a>, enter your repository name, and copy <code>data-repo-id</code> and <code>data-category-id</code> into <code>env.yaml</code> (or env vars: <code>GISCUS_REPO_ID</code> / <code>GISCUS_CATEGORY_ID</code>)` +
			`</div>` +
			`</details>`
	}

	js := fmt.Sprintf(`
window.addEventListener('load', function() {
    var checkExist = setInterval(function() {
        var swaggerContainer = document.getElementById('swagger-ui');
        if (!swaggerContainer) return;
        clearInterval(checkExist);

        var wrapper = document.createElement('div');
        wrapper.id = 'giscus-discussions-wrapper';
        wrapper.innerHTML = [
            '<div class="giscus-header">',
            '    <div>',
            '        <h3 class="giscus-title">💬 API Documentation Feedback & Discussions</h3>',
            '        <p class="giscus-desc">Frontend & Developer Collaboration: Have questions, suggestions, or spotted an issue with an endpoint? Leave a comment below. All discussions sync directly with <strong>GitHub Discussions</strong> for this repository.</p>',
            '    </div>',
            '    <span class="giscus-badge">GitHub Discussions</span>',
            '</div>',
            %q,
            '<div class="giscus"></div>'
        ].join('');

        swaggerContainer.appendChild(wrapper);

        var script = document.createElement('script');
        script.src = 'https://giscus.app/client.js';
        script.setAttribute('data-repo', %q);
        script.setAttribute('data-repo-id', %q);
        script.setAttribute('data-category', %q);
        script.setAttribute('data-category-id', %q);
        script.setAttribute('data-mapping', %q);
        script.setAttribute('data-strict', %q);
        script.setAttribute('data-reactions-enabled', %q);
        script.setAttribute('data-emit-metadata', %q);
        script.setAttribute('data-input-position', %q);
        script.setAttribute('data-theme', %q);
        script.setAttribute('data-lang', %q);
        script.setAttribute('crossorigin', 'anonymous');
        script.async = true;

        document.body.appendChild(script);
    }, 200);
});
`, guideHTML, repo, repoID, category, categoryID, mapping, strict, reactions, emitMetadata, inputPosition, theme, lang)

	return template.JS(js)
}
