package main

import (
	"fmt"
	"haruweb/logging"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	// "github.com/gofiber/fiber/v3/middleware/static"
	"github.com/gofiber/template/html/v3"
)

func main() {
	// fmt.Println("Hello, World!")

	// logging.Info("failed login", "ip", "192.168.1.1", "status", 403)
	// logging.Debug("failed login", "ip", "192.168.1.1", "status", 403)
	// logging.Warn("failed login", "ip", "192.168.1.1", "status", 403)
	// logging.Error("failed login", "ip", "192.168.1.1", "status", 403)

	// app := fiber.New()

	// app.Get("/book/*", static.New("/home/developer/Documents/book"))

	// app.Get("/", func(c fiber.Ctx) error {
	// 	return c.Render("index", fiber.Map{
	// 		"Title": "Hello, World!",
	// 	})
	// })

	// type User struct {
	// 	Name  string `json:"name"`
	// 	Email string `json:"email"`
	// }

	// app.Get("/user", func(c fiber.Ctx) error {
	// 	user := User{Name: "John Doe", Email: "john@example.com"}
	// 	return c.JSON(user)
	// })

	// app.Get("/sid", func(c fiber.Ctx) error {
	// 	return c.Download("/home/developer/Documents/book/math/LADR4eChinese.pdf")
	// })

	// app.Get("/sid2", func(c fiber.Ctx) error {
	// 	return c.SendFile("/home/developer/Documents/book/math/LADR4eChinese.pdf")
	// })

	engine := html.New("./templates", ".tpl")
	app := fiber.New(fiber.Config{
		Views: engine,
	})

	// Define a route for the home page
	app.Get("/", func(c fiber.Ctx) error {
		return c.Render("index", nil)
	})

	// Define a route for streaming video
	app.Get("/stream", streamVideov2)

	logging.Info("Server started on :3000")
	app.Listen(":3000")

}

// streamVideo
func streamVideov1(ctx fiber.Ctx) error {
	filePath := "/home/developer/Documents/TiCao01.avi"
	return ctx.SendFile(filePath)
}

func streamVideov2(ctx fiber.Ctx) error {

	// filePath := "/home/developer/Documents/Night-In-Paris.mp4"
	// filePath := "/home/developer/Documents/book/mp4/IRCOMP1024_APR22.mp4"
	// filePath := "/home/developer/Documents/TiCao01.mp4"
	filePath := "/home/developer/Documents/output33.mp4"

	// Open the video file
	file, err := os.Open(filePath)
	if err != nil {
		logging.Info("Error opening video file:", err)
		return ctx.Status(fiber.StatusInternalServerError).SendString("Internal Server Error")
	}
	defer file.Close()

	// Get the file size
	fileInfo, err := file.Stat()
	if err != nil {
		logging.Info("Error getting file information:", err)
		return ctx.Status(fiber.StatusInternalServerError).SendString("Internal Server Error")
	}

	// get the file mime informations
	mimeType := mime.TypeByExtension(filepath.Ext(filePath))
	logging.Info("Streaming video file:", "path", filePath, "size", fileInfo.Size(), "mime", mimeType)
	// get file size
	fileSize := fileInfo.Size()

	// Get the range header from the request
	rangeHeader := ctx.GetReqHeaders()["range"]
	if len(rangeHeader) > 0 {
		var start, end int64

		ranges := strings.Split(rangeHeader[0], "=")
		if len(ranges) != 2 {
			logging.Info("Invalid Range Header:", err)
			return ctx.Status(http.StatusInternalServerError).SendString("Internal Server Error")
		}

		byteRange := ranges[1]
		byteRanges := strings.Split(byteRange, "-")

		// get the start range
		start, err := strconv.ParseInt(byteRanges[0], 10, 64)
		if err != nil {
			logging.Info("Error parsing start byte position:", err)
			return ctx.Status(fiber.StatusInternalServerError).SendString("Internal Server Error")
		}

		// Calculate the end range
		if len(byteRanges) > 1 && byteRanges[1] != "" {
			end, err = strconv.ParseInt(byteRanges[1], 10, 64)
			if err != nil {
				logging.Info("Error parsing end byte position:", err)
				return ctx.Status(fiber.StatusInternalServerError).SendString("Internal Server Error")
			}
		} else {
			end = fileSize - 1
		}

		// Setting required response headers
		ctx.Set(fiber.HeaderContentRange, fmt.Sprintf("bytes %d-%d/%d", start, end, fileInfo.Size())) // Set the Content-Range header
		ctx.Set(fiber.HeaderContentLength, strconv.FormatInt(end-start+1, 10))                        // Set the Content-Length header for the range being served
		ctx.Set(fiber.HeaderContentType, mimeType)                                                    // Set the Content-Type
		ctx.Set(fiber.HeaderAcceptRanges, "bytes")                                                    // Set Accept-Ranges
		ctx.Status(fiber.StatusPartialContent)                                                        // Set the status code to 206 (Partial Content)

		// Seek to the start position
		_, seekErr := file.Seek(start, io.SeekStart)
		if seekErr != nil {
			logging.Info("Error seeking to start position:", seekErr)
			return ctx.Status(fiber.StatusInternalServerError).SendString("Internal Server Error")
		}

		// Copy the specified range of bytes to the response
		_, copyErr := io.CopyN(ctx.Response().BodyWriter(), file, end-start+1)
		if copyErr != nil {
			logging.Info("Error copying bytes to response:", copyErr)
			return ctx.Status(fiber.StatusInternalServerError).SendString("Internal Server Error")
		}

	} else {
		// If no Range header is present, serve the entire video
		ctx.Set("Content-Length", strconv.FormatInt(fileSize, 10))
		_, copyErr := io.Copy(ctx.Response().BodyWriter(), file)
		if copyErr != nil {
			logging.Info("Error copying entire file to response:", copyErr)
			return ctx.Status(fiber.StatusInternalServerError).SendString("Internal Server Error")
		}
	}

	return nil

}
