package ginx

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"log"
	"net/http"
	"strconv"
)

var vector *prometheus.CounterVec

func InitCounter(opt prometheus.CounterOpts) {
	vector = prometheus.NewCounterVec(opt, []string{"code"})
	prometheus.MustRegister(vector)
}

func WrapBody[Req any](fn func(*gin.Context, Req) (Result, error)) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var req Req
		if err := ctx.ShouldBind(&req); err != nil {
			log.Println(err)
			ctx.JSON(http.StatusOK, Result{Code: 400000000, Message: "参数错误"})
			return
		}
		res, err := fn(ctx, req)
		if err != nil {
			log.Println("执行业务逻辑失败", err)
		}

		vector.WithLabelValues(strconv.Itoa(res.Code)).Inc()
		ctx.JSON(http.StatusOK, res)
	}
}

func WrapClaims(fn func(*gin.Context, UserClaims) (Result, error)) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// 可以用包变量来配置，还是那句话，因为泛型的限制，这里只能用包变量
		rawVal, ok := ctx.Get("user")
		if !ok {
			ctx.AbortWithStatus(http.StatusUnauthorized)
			log.Println("无法获得 claims,path", ctx.Request.URL.Path)
			return
		}
		// 注意，这里要求放进去 ctx 的不能是*UserClaims，这是常见的一个错误
		claims, ok := rawVal.(UserClaims)
		if !ok {
			ctx.AbortWithStatus(http.StatusUnauthorized)
			log.Println("无法获得 claims,path", ctx.Request.URL.Path)
			return
		}
		res, err := fn(ctx, claims)
		if err != nil {
			log.Println("执行业务逻辑失败", err)
		}

		ctx.JSON(http.StatusOK, res)
	}
}

func WrapBodyAndClaims[Req any](fn func(*gin.Context, Req, UserClaims) (Result, error)) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var req Req
		if err := ctx.ShouldBind(&req); err != nil {
			log.Println(err)
			ctx.JSON(http.StatusOK, Result{Code: 400000000, Message: "参数错误"})
			return
		}
		rawVal, ok := ctx.Get("user")
		if !ok {
			ctx.AbortWithStatus(http.StatusUnauthorized)
			log.Println("无法获得 claims,path", ctx.Request.URL.Path)
			return
		}

		// 注意，这里要求放进去 ctx 的不能是*UserClaims，这是常见的一个错误
		claims, ok := rawVal.(UserClaims)
		if !ok {
			ctx.AbortWithStatus(http.StatusUnauthorized)
			log.Println("无法获得 claims,path", ctx.Request.URL.Path)
			return
		}
		fmt.Println(claims)

		res, err := fn(ctx, req, claims)
		if err != nil {
			log.Println("执行业务逻辑失败", err)
		}
		vector.WithLabelValues(strconv.Itoa(res.Code)).Inc()

		//vector.WithLabelValues(strconv.Itoa(res.Code)).Inc()
		ctx.JSON(http.StatusOK, res)
	}
}
