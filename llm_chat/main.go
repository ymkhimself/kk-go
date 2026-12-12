package main

import (
	"context"
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"github.com/openai/openai-go/v3/responses"
)

func main() {
	ctx := context.Background()
	_ = godotenv.Load("../.env")
	//fmt.Println(os.Getenv("OPENAI_BASE_URL"), os.Getenv("OPENAI_API_KEY"), os.Getenv("OPENAI_MODEL"))
	options := []option.RequestOption{
		option.WithAPIKey(os.Getenv("OPENAI_API_KEY")),
		option.WithBaseURL(os.Getenv("OPENAI_BASE_URL")),
	}
	client := openai.NewClient(options...)
	stream := client.Responses.NewStreaming(ctx, responses.ResponseNewParams{
		Model: os.Getenv("OPENAI_MODEL"),
		Input: responses.ResponseNewParamsInputUnion{
			OfString: openai.String("你好，你是谁"),
		},
	})
	defer func() {
		stream.Close()
	}()
	for stream.Next() {
		event := stream.Current()
		fmt.Print(event.Delta)


	}
	if stream.Err() != nil {
		fmt.Printf("流式请求底层错误: %+v\n", stream.Err())
	}

}
