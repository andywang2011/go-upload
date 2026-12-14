package coscred

import (
	sts "github.com/tencentyun/qcloud-cos-sts-sdk/go"
)

type credentialGetter interface {
	GetCredential(opt *sts.CredentialOptions) (*sts.CredentialResult, error)
}
