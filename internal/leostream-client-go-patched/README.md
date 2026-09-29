## Leostream Client (Go)

A Go library for the Leostream REST API

To install it in you Golang project add this to you imports:
```
import "gitlab.com/hocmodo/leostream-client-go"
```
of the code you want to use it in.

Then run the following command to initiate your program as a module:
```bash
% go mod init somemodule
go: creating new go.mod: module somemodule
go: to add module requirements and sums:
	go mod tidy
```

Then run the following command to download the package:
```bash
% go mod tidy
go: finding module for package gitlab.com/hocmodo/leostream-client-go
go: downloading gitlab.com/hocmodo/leostream-client-go v0.0.6
go: found gitlab.hocmodo.com/hocmodo/leostream-client-go in gitlab.com/hocmodo/leostream-client-go v0.0.6
```



To use it in your code you can do something like this:

First set the credentials as environment variables:
```bash
export LEOSTREAM_API_HOSTNAME=https://leostream.host
export LEOSTREAM_API_USERNAME=username
export LEOSTREAM_API_PASSWORD=password
export LEOSTREAM_API_SSL_INSECURE=True # If you want to ignore SSL errors
```

Then you can use the following code to get the list of pools(note the import):

```

package main

import (
    "fmt"
    "os"
    "gitlab.com/hocmodo/leostream-client-go"
)

func main() {

        host := os.Getenv("LEOSTREAM_API_HOSTNAME")
        username := os.Getenv("LEOSTREAM_API_USERNAME")
        password := os.Getenv("LEOSTREAM_API_PASSWORD")

        // Create a new Leostream client using the configuration values
        client, err := leostream.NewClient(&host, &username, &password)

        // Get the list of pools
        pools, err:= client.GetPools()

        // Check if there was an error
        if err != nil {
            fmt.Println(err)

            return
        }

        // Print the list of pools
        for _, pool := range pools {
        fmt.Println(pool.Name)

    }
}

```

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details
