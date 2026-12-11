module github.com/andywang2011/go-upload/examples/cos

go 1.27.4

require (
	github.com/andywang2011/go-upload v0.2.2
	github.com/andywang2011/go-upload/tencent v0.0.0
)

require (
	github.com/clbanning/mxj v1.8.4 // indirect
	github.com/google/go-querystring v1.2.0 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/mitchellh/mapstructure v1.5.0 // indirect
	github.com/mozillazg/go-httpheader v0.4.0 // indirect
	github.com/tencentyun/cos-go-sdk-v5 v0.7.76 // indirect
)

replace github.com/andywang2011/go-upload => ../..

replace github.com/andywang2011/go-upload/tencent => ../../tencent
