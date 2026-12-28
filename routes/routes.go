package routes

import (
	"html/template"
	"strings"

	"github.com/duke-git/lancet/v2/strutil"
	"github.com/muety/wakapi/helpers"

	"github.com/duke-git/lancet/v2/datetime"
	"github.com/muety/wakapi/config"
	"github.com/muety/wakapi/models"
	"github.com/muety/wakapi/utils"
	"github.com/muety/wakapi/views"
)

var templates map[string]*template.Template

func Init() {
	loadTemplates()
}

func DefaultTemplateFuncs() template.FuncMap {
	return template.FuncMap{
		"json":           utils.Json,
		"date":           helpers.FormatDateHuman,
		"datetime":       helpers.FormatDateTimeHuman,
		"datetimetz":     helpers.FormatDateTimeHumanTZ,
		"simpledate":     helpers.FormatDate,
		"simpledatetime": helpers.FormatDateTime,
		"duration":       helpers.FmtWakatimeDuration,
		"floordate":      datetime.BeginOfDay,
		"ceildate":       utils.CeilDate,
		"title":          strings.Title,
		"join":           strings.Join,
		"add":            add,
		"mulf64":         mulF64,
		"capitalize":     strutil.UpperFirst,
		"lower":          strings.ToLower,
		"toRunes":        utils.ToRunes,
		"localTZOffset":  utils.LocalTZOffset,
		"entityTypes":    models.SummaryTypes,
		"strslice":       utils.SubSlice[string],
		"typeName":       typeName,
		"isDev": func() bool {
			return config.Get().IsDev()
		},
		"getBasePath": func() string {
			return config.Get().Server.BasePath
		},
		"getPublicUrl": func() string {
			return config.Get().Server.PublicUrl
		},
		"getPublicHost": func() string {
			return helpers.PublicHostname("wakapi")
		},
		"getVersion": func() string {
			return config.Get().Version
		},
		"getDbType": func() string {
			return strings.ToLower(config.Get().Db.Type)
		},
		"getCacheBuster": func() string {
			cfg := config.Get()
			if v := config.Get().Version; v != "dev" {
				return v
			}
			return cfg.AppStartTimestamp()
		},
		"htmlSafe": func(html string) template.HTML {
			return template.HTML(html)
		},
		"urlSafe": func(s string) template.URL {
			return template.URL(s)
		},
		"cssSafe": func(s string) template.CSS {
			return template.CSS(s)
		},
		"avatarUrlTemplate": func() string {
			return config.Get().App.AvatarURLTemplate
		},
		"defaultWakatimeUrl": func() string {
			return config.WakatimeApiUrl
		},
	}
}

func typeName(t uint8) string {
	if t == models.SummaryProject {
		return "项目"
	}
	if t == models.SummaryLanguage {
		return "语言"
	}
	if t == models.SummaryEditor {
		return "编辑器"
	}
	if t == models.SummaryOS {
		return "操作系统"
	}
	if t == models.SummaryMachine {
		return "机器"
	}
	if t == models.SummaryLabel {
		return "标签"
	}
	if t == models.SummaryBranch {
		return "分支"
	}
	if t == models.SummaryEntity {
		return "条目"
	}
	if t == models.SummaryCategory {
		return "分类"
	}
	return "未知"
}

func loadTemplates() {
	// Use local file system when in 'dev' environment, go embed file system otherwise
	templateFs := config.ChooseFS("views", views.TemplateFiles)
	if tpls, err := utils.LoadTemplates(templateFs, DefaultTemplateFuncs()); err == nil {
		templates = tpls
	} else {
		panic(err)
	}
}

func defaultErrorRedirectTarget() string {
	return config.Get().Server.BasePath + "/"
}

func add(i, j int) int {
	return i + j
}

func mulF64(i, j float64) float64 {
	return i * j
}
