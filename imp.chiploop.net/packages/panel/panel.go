package panel

import (
	"fmt"
	"os"
	"text/template"

	"github.com/valyala/fasthttp"
)

type D404tpl struct {
	Lasturi string
	Fullurl string
}

func D404(ctx *fasthttp.RequestCtx) {
	ctx.SetContentType("text/html; charset=utf-8")
	tmpl, err := template.ParseFiles("./templates/404.html")
	if err != nil {
		fmt.Println("create template failed, err", err)
		ctx.Redirect("/static/403.html", 307)
		ctx.SetStatusCode(fasthttp.StatusTemporaryRedirect)
		return
	}
	c404 := D404tpl{Lasturi: string(ctx.URI().LastPathSegment()), Fullurl: string(ctx.URI().FullURI())}
	tmpl.Execute(ctx, c404)
	ctx.SetStatusCode(fasthttp.StatusNotFound)
}

func statictemplate(ctx *fasthttp.RequestCtx, filename string, item any) {
	ctx.SetContentType("text/html; charset=utf-8")

	tmpl, err := template.ParseFiles("./templates/" + filename)
	if err != nil {
		fmt.Println("create template failed, err", err)
		ctx.Redirect("/static/403.html", 307)
		ctx.SetStatusCode(fasthttp.StatusTemporaryRedirect)
		return
	}
	tmpl.Execute(ctx, item)
	ctx.SetStatusCode(fasthttp.StatusOK)
}

func staticfileget(ctx *fasthttp.RequestCtx, filename string) {
	ctx.SetContentType("text/html; charset=utf-8")
	file, err := os.ReadFile("./templates/" + filename)
	if err != nil {
		fmt.Println("Requesting file", string(ctx.URI().LastPathSegment()), "does not exist. err:", err)
		D404(ctx)
		return
	}
	ctx.Write(file)
	ctx.SetStatusCode(fasthttp.StatusOK)
}

var visited int64

type Index struct {
	Visited   int64
	McMillian string
	TGD       string
	Trump     string
	COVID     string
	GOOD      bool
}

func Index_page_get(ctx *fasthttp.RequestCtx) {
	visited++
	var index Index
	index.Visited = visited
	index.GOOD = true
	cookieid := string(ctx.Request.Header.Cookie("McMillian"))
	if cookieid == "1" {
		index.McMillian = "racial difference &#10003; class difference &#10003;"
	} else {
		index.GOOD = false
		index.McMillian = "racial difference ? class difference ?"
	}
	cookieid = string(ctx.Request.Header.Cookie("TGD"))
	if cookieid == "2" {
		index.TGD = "racial difference &#10007; class difference &#10003;"
	} else {
		index.GOOD = false
		index.TGD = "racial difference ? class difference ?"
	}
	cookieid = string(ctx.Request.Header.Cookie("Trump"))
	if cookieid == "3" {
		index.Trump = "racial difference &#10007; class difference &#10003;"
	} else {
		index.GOOD = false
		index.Trump = "racial difference ? class difference ?"
	}
	cookieid = string(ctx.Request.Header.Cookie("COVID"))
	if cookieid == "4" {
		index.COVID = "racial difference &#10003; class difference &#10007;"
	} else {
		index.GOOD = false
		index.COVID = "racial difference ? class difference ?"
	}
	statictemplate(ctx, "index.html", index)
}
func McMillian_page_get(ctx *fasthttp.RequestCtx) {
	var cookie fasthttp.Cookie
	cookie.SetPath("/")
	cookie.SetMaxAge(30 * 86400)
	cookie.SetSameSite(fasthttp.CookieSameSiteDisabled)
	cookie.SetValue("1")
	cookie.SetKey("McMillian")
	visited++
	statictemplate(ctx, "McMillian.html", visited)
	ctx.Response.Header.SetCookie(&cookie)
}
func TGD_page_get(ctx *fasthttp.RequestCtx) {
	var cookie fasthttp.Cookie
	cookie.SetPath("/")
	cookie.SetMaxAge(30 * 86400)
	cookie.SetSameSite(fasthttp.CookieSameSiteDisabled)
	cookie.SetValue("2")
	cookie.SetKey("TGD")
	visited++
	statictemplate(ctx, "TGD.html", visited)
	ctx.Response.Header.SetCookie(&cookie)
}
func EJ_page_get(ctx *fasthttp.RequestCtx) {
	var cookie fasthttp.Cookie
	cookie.SetPath("/")
	cookie.SetMaxAge(30 * 86400)
	cookie.SetSameSite(fasthttp.CookieSameSiteDisabled)
	cookie.SetValue("3")
	cookie.SetKey("Trump")
	visited++
	statictemplate(ctx, "EJ.html", visited)
	ctx.Response.Header.SetCookie(&cookie)
}
func Covid_page_get(ctx *fasthttp.RequestCtx) {
	var cookie fasthttp.Cookie
	cookie.SetPath("/")
	cookie.SetMaxAge(30 * 86400)
	cookie.SetSameSite(fasthttp.CookieSameSiteDisabled)
	cookie.SetValue("4")
	cookie.SetKey("COVID")
	visited++
	statictemplate(ctx, "covid.html", visited)
	ctx.Response.Header.SetCookie(&cookie)
}
func Why_page_get(ctx *fasthttp.RequestCtx) {
	staticfileget(ctx, "why.html")
}
func Reference_page_get(ctx *fasthttp.RequestCtx) {
	visited++
	statictemplate(ctx, "reference.html", visited)
}

func init() {
	visited = 0
}
