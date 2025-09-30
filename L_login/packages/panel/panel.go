package panel

import (
	"L_login/packages/define"
	"L_login/packages/encryption"
	"L_login/packages/mongodb"
	"context"
	"fmt"
	"html/template"
	"os"

	"github.com/valyala/fasthttp"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type D404tpl struct {
	Lasturi string
	Fullurl string
}

var collection_users *mongo.Collection

func INIT() {
	collection_users = mongodb.Mongodb_GetCollection("Lusers")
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

func Register_page_get(ctx *fasthttp.RequestCtx) {
	staticfileget(ctx, "register.html")
}

func Register_page_post(ctx *fasthttp.RequestCtx) {

	var newuser define.DB_User_nonid
	newuser.Username = string(ctx.FormValue("account"))
	newuser.Email = string(ctx.FormValue("Email"))

	filter := bson.D{{"Username", newuser.Username}}
	err := collection_users.FindOne(context.TODO(), filter).Err()
	if err != mongo.ErrNoDocuments {
		if err != nil {
			panic(err)
		}
		ctx.SetContentType("text/html; charset=utf-8")
		var tmpl *template.Template
		tmpl, err = template.ParseFiles("templates/register.html")
		if err != nil {
			fmt.Println("create template failed, err", err)
			ctx.Redirect("/static/403.html", 307)
			ctx.SetStatusCode(fasthttp.StatusTemporaryRedirect)
			return
		}
		tmpl.Execute(ctx, "This username is already registered")
		ctx.SetStatusCode(fasthttp.StatusOK)
		return
	}

	filter = bson.D{{"Email", newuser.Email}}
	err = collection_users.FindOne(context.TODO(), filter).Err()
	if err != mongo.ErrNoDocuments {
		if err != nil {
			panic(err)
		}
		ctx.SetContentType("text/html; charset=utf-8")
		var tmpl *template.Template
		tmpl, err = template.ParseFiles("templates/register.html")
		if err != nil {
			fmt.Println("create template failed, err", err)
			ctx.Redirect("/static/403.html", 307)
			ctx.SetStatusCode(fasthttp.StatusTemporaryRedirect)
			return
		}
		tmpl.Execute(ctx, "This E-mail is already registered")
		ctx.SetStatusCode(fasthttp.StatusOK)
		return
	}

	passhashed := encryption.CreatePassword(string(ctx.FormValue("password")))
	newuser.PasswordHashed = passhashed.Hashedpassword
	newuser.Salt = passhashed.Salt
	newuser.Iterations = passhashed.Iterations
	var res *mongo.InsertOneResult
	res, err = collection_users.InsertOne(context.TODO(), newuser)
	if err != nil {
		panic(err)
	}
	fmt.Println("New user inserted with ID:", res.InsertedID)
	ctx.SetStatusCode(fasthttp.StatusOK)
}
