package fortniteapicom

type aesConfig struct {
	keyFormat string
}

type AESOption func(*aesConfig)

// WithKeyFormat sets the format of the returned keys from Client.GetAESKeys.
func WithKeyFormat(format AESKeyFormat) AESOption {
	return func(o *aesConfig) {
		o.keyFormat = string(format)
	}
}

// WithKeyFormatHex is shorthand for WithKeyFormat(AESKeyFormatHex).
func WithKeyFormatHex() AESOption {
	return WithKeyFormat(AESKeyFormatHex)
}

// WithKeyFormatHex is shorthand for WithKeyFormat(AESKeyFormatBase64).
func WithKeyFormatBase64() AESOption {
	return WithKeyFormat(AESKeyFormatBase64)
}
