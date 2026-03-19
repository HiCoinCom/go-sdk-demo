package main

import (
    "fmt"
    "log"

    "chainup.com/go-sdk/custody"
)

func main() {
    client, err := custody.NewWaasClientBuilder().
        SetAppID("your-app-id").
        SetPrivateKey("MIIEqQIBAAKCAQEApgo+3lyqPBX1CMwrFqnG/MiLrhR9VVBzLueSCCNW7a6wMz4Y1dYF1ltpM7DT+BbgEsV20UjLV76A7H81QmMWsAa8D5J0AO3R61WstjvMqJmKx4sb4SXgCzWHj0RPBytykqRSUm9S8/o6y3ieJ9wKOlMwilBmH82b46psavSo4KkgnU2LG4K6FMICHB4EQ+3sB9t2kjRTtPEjBmhjcoGFlDK7a3zzNSVpr032tHChB+nljmQbZUyzIZ1HpWzBZlA3+xZrs45Uw8BuFVy114slCpFf7Wnpq7PFGRcT7eSjxkh/7nGGfFKuSGny+Q1RZwObivnUtHOTOtkg2Q5JGmVF4wIDAQABAoIBAGImJEulUyv5fsMYjU/0RCAhHBBnJD9OMwhC8tvEqBoP7TAdQOkGfqTbnDBmEqbQPtxZxYapFSpk/ijOeVko4bxj/r7lv5Tc//2ww0tlxfDT8mlKHczVar61gdB6fIysbimo4NDB5bM6845bWoINXC5mBod8RyH9k+PXBTyp2qtfIBu4n3qvlosmzEAXA8O68EzxYwniK5sPJA9cmws8LpMSaA7sa44UTVJV9n6TXNYDhusgPQ10a/vDes8JQWmnBiWOlCsBZgp9zoJbvUt5Z1bZikDXfGInl9hB6DLVRflZHsprwUhJah5B99DFZnH6mI4nfrqWB63wuYBUwEjGxmECgYkA58vhThIi73N4/IImTEj2pM3dt5TkEqNGMfwUpxScZ4dpzRBxeaTMmCm2KMtWPDeNxURO4MHQ30VN45JRddx0S6O5PSsc1BJygWEdYNi8DyOvnQDHv+YxJf+vlkmts6x9uCS75Ho++/Jr5kjGnB0Wnf4fLsNttXrsSL8W+fTzgJ7uLYEzMm7w1wJ5ALdgo9i95dyHfdc9yjUQUcGXZm7mNe07JMmxl6vp7XwY0vC5X+VLbnL45Tb4w0KB66336OCNh3r22QT9Khk204NV7ZKsn7plvItWdCMvxce4uQj3mwy2DaqHkmlTjfxt4L1btxBnVQNJ7/9JzsNwhNtwzmafPWzV1QKBiHKZMMXZX55E1673ZZnXhOFLym8l1HCGeoDh4RANt5nTr/IrS/7ZBDHChYW7qeHRkWzS7bBfAjYwXGbDgzSjDngK9N0SAIm0qRnf+pdT7/4IJZ2Ysijk1K21sIi72n33LJyqxJ4b9iG347KRjmfGVdU8uwvyoL3VjRYWK3TerriLWrPyqW4ovTcCeFtcJ2VVfs63Jkf1PefgAIttrZf008skWzitZP4+ZpYcHAPYp2EqipV3UWNo3oclCVE8IOa3PFdT4l1s7+tt+EUHq3wWyuFnzF6zLNtW8reFXZKNIc9caESclKIrAaNQ7tYIepUOljk0PgC3Oe7/AQH/GqXgEg9GHQKBiQDU7vhftt0Ga/AetnRC+rVH+yfqnieXoHJpln+R4AY8dUNjbFjtq/X+WEstZsMdRrUkrIZUMPXyR/FCLtzgjXyc9tJrPZ+xMK337dIPEw50phQe+EAguEyMldwRlmxksgr7+OxFuVZxiPktr7Rk6J2ld14VoYvYsOe99yeqUY25A514+WweIN6U").
        SetPublicKey("MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEA2q07MXfECHOZgtW9XyFF/8Ju/NJeYYbRftmov0qGRD7FAErPGQKVmVllLOuPOqAMudW4Lohsj3y8it/xnKApj6IEEheeE9sgLrcIdFzMxiUc+/xxzvlVM+ixQEoVVgb0+8cRhkEkB7jhmcC55+6fjnRru5iJ82iZR1gw4rdPZ4EZLWxLeP4CrXKIaV1TKscqcYvrDSew2XISVQIRO9zH/bXzZ76+4G6DNh+2VxzOdJBFirKmyJQImyXiiDFr01x59FseM6IGx56nSQ9+TKWxTKcSTVr5xuDyQT73jy2ly+22dJKrK414HsqYpf5iNxKzB28lSS0Az30BH7Cq5osFjQIDAQAB").
        SetDebug(true).
        Build()
    if err != nil {
        log.Fatal(err)
    }
    accountAPI := client.GetAccountAPI()
    account, err := accountAPI.GetUserAccount(12345, "BTC")
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("balance: %s\n", account.Data.NormalBalance.String())
}
