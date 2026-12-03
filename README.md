Client implementation for https://fortnite-api.com written in go.

Simple AES Key Fetch Example:

```
import (
	"context"
	"log"
	"os"

	fn "github.com/8h9x/fortniteapicom"
)

func main() {
	client := fn.NewClient(
		fn.WithAPIKey(os.Getenv("SUPER_SECRET_API_KEY")),
	)

	keys, err := client.GetAESKeys(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	log.Println("AES mainKey:", keys.MainKey)
}
```
