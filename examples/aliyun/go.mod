module github.com/andywang2011/go-upload/examples/aliyun

go 1.27.4

require (
	github.com/andywang2011/go-upload v0.2.2
	github.com/andywang2011/go-upload/aliyun v0.0.0
)

require (
	github.com/aliyun/aliyun-oss-go-sdk v3.0.2+incompatible // indirect
	github.com/kr/pretty v0.3.1 // indirect
	github.com/rogpeppe/go-internal v1.12.0 // indirect
	golang.org/x/time v0.16.0 // indirect
)

replace github.com/andywang2011/go-upload => ../..

replace github.com/andywang2011/go-upload/aliyun => ../../aliyun
