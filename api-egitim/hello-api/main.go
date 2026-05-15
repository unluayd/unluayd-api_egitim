package main

import "fmt"
import "github.com/gofiber/fiber/v3"

func main(){
	fmt.Println("API eğitimi başladı")

	app := fiber.New()

	app.Get("/hello", func(c fiber.Ctx) error {
		return c.SendString("Merhaba Api")
	})

	app.Get("/selam", func(c fiber.Ctx) error {
		return c.SendString("Selam Api")
	})

	app.Get("/selam/:isim", func(c fiber.Ctx) error {
		isim := c.Params("isim")
		return c.SendString("Selam " + isim)
	})

	app.Get("/json", func(c fiber.Ctx) error {
		data := fiber.Map{
			"mesaj": "Merhaba Api",
			"durum": "başarılı",
		}
		return c.JSON(data)
	})

	app.Get("/karsilastir", func(c fiber.Ctx) error {
		isim := c.Query("isim")
		return c.SendString("Selam " + isim)
	})

	app.Post("/kullanici", func(c fiber.Ctx) error {
		type Kullanici struct {
			Isim string `json:"isim"`
		}
		var k Kullanici
		if err := c.Bind().Body(&k); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"mesaj": "Hatalı istek",
				"hata": err.Error(),
			})
		}
		return c.JSON(fiber.Map{
			"mesaj": "Kullanici alindi",
			"isim": k.Isim,
		})
	})

	app.Listen(":3000")
}