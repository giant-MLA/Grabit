module kafka-test

go 1.24.0

require (
	github.com/paymentplatform/payment-gateway-service v0.0.0
	github.com/segmentio/kafka-go v0.4.49
)

require (
	github.com/jinzhu/inflection v1.0.0 // indirect
	github.com/jinzhu/now v1.1.5 // indirect
	github.com/klauspost/compress v1.15.9 // indirect
	github.com/pierrec/lz4/v4 v4.1.15 // indirect
	golang.org/x/text v0.29.0 // indirect
	gorm.io/gorm v1.31.0 // indirect
)

replace github.com/paymentplatform/payment-gateway-service => ../..
