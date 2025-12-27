package main

import (
	"html/template"
	"net/http"
	"log"
)

// Struct untuk produk baju
type Product struct {
	ID    int
	Name  string
	Price float64
	Image string
	Desc  string
}

// Data produk
var products = []Product{
	{ID: 1, Name: "Kemeja Formal", Price: 150000, Image: "/images/kemeja.jpg", Desc: "Kemeja formal berkualitas tinggi untuk acara resmi"},
	{ID: 2, Name: "Kaos Santai", Price: 85000, Image: "/images/kaos.jpg", Desc: "Kaos nyaman untuk aktivitas sehari-hari"},
	{ID: 3, Name: "Jaket Hoodie", Price: 200000, Image: "/images/jaket.jpg", Desc: "Jaket hoodie hangat untuk musim dingin"},
	{ID: 4, Name: "Celana Jeans", Price: 180000, Image: "/images/jeans.jpg", Desc: "Celana jeans model terbaru yang trendy"},
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	tmpl := `
<!DOCTYPE html>
<html lang="id">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Toko Baju Online - Fashion Terbaru</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        
        body {
            font-family: Arial, sans-serif;
            line-height: 1.6;
            color: #333;
        }
        
        header {
            background-color: #2c3e50;
            color: white;
            padding: 1rem 0;
            position: sticky;
            top: 0;
            z-index: 100;
        }
        
        .container {
            max-width: 1200px;
            margin: 0 auto;
            padding: 0 20px;
        }
        
        .header-content {
            display: flex;
            justify-content: space-between;
            align-items: center;
        }
        
        .logo {
            font-size: 1.8rem;
            font-weight: bold;
        }
        
        nav ul {
            display: flex;
            list-style: none;
        }
        
        nav ul li {
            margin-left: 2rem;
        }
        
        nav ul li a {
            color: white;
            text-decoration: none;
            transition: color 0.3s;
        }
        
        nav ul li a:hover {
            color: #3498db;
        }
        
        .hero {
            background: linear-gradient(rgba(0,0,0,0.5), rgba(0,0,0,0.5)), url('/images/hero-bg.jpg');
            background-size: cover;
            background-position: center;
            height: 500px;
            display: flex;
            align-items: center;
            justify-content: center;
            text-align: center;
            color: white;
        }
        
        .hero-content {
            max-width: 800px;
            padding: 2rem;
        }
        
        .hero h1 {
            font-size: 3rem;
            margin-bottom: 1rem;
        }
        
        .hero p {
            font-size: 1.2rem;
            margin-bottom: 2rem;
        }
        
        .btn {
            display: inline-block;
            background: #3498db;
            color: white;
            padding: 12px 30px;
            text-decoration: none;
            border-radius: 5px;
            transition: background 0.3s;
        }
        
        .btn:hover {
            background: #2980b9;
        }
        
        .section {
            padding: 4rem 0;
        }
        
        .section-title {
            text-align: center;
            margin-bottom: 3rem;
            font-size: 2.5rem;
            color: #2c3e50;
        }
        
        .products {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
            gap: 2rem;
        }
        
        .product-card {
            border: 1px solid #ddd;
            border-radius: 8px;
            overflow: hidden;
            box-shadow: 0 4px 8px rgba(0,0,0,0.1);
            transition: transform 0.3s;
        }
        
        .product-card:hover {
            transform: translateY(-5px);
        }
        
        .product-image {
            width: 100%;
            height: 200px;
            object-fit: cover;
        }
        
        .product-info {
            padding: 1rem;
        }
        
        .product-name {
            font-size: 1.2rem;
            margin-bottom: 0.5rem;
        }
        
        .product-price {
            color: #e74c3c;
            font-weight: bold;
            font-size: 1.2rem;
            margin-bottom: 0.5rem;
        }
        
        .product-desc {
            color: #666;
            font-size: 0.9rem;
            margin-bottom: 1rem;
        }
        
        footer {
            background: #2c3e50;
            color: white;
            text-align: center;
            padding: 2rem 0;
        }
        
        @media (max-width: 768px) {
            .header-content {
                flex-direction: column;
            }
            
            nav ul {
                margin-top: 1rem;
            }
            
            nav ul li {
                margin: 0 1rem;
            }
            
            .hero h1 {
                font-size: 2rem;
            }
        }
    </style>
</head>
<body>
    <header>
        <div class="container">
            <div class="header-content">
                <div class="logo">TokoBajuKu</div>
                <nav>
                    <ul>
                        <li><a href="#home">Beranda</a></li>
                        <li><a href="#products">Produk</a></li>
                        <li><a href="#about">Tentang</a></li>
                        <li><a href="#contact">Kontak</a></li>
                    </ul>
                </nav>
            </div>
        </div>
    </header>

    <section id="home" class="hero">
        <div class="hero-content">
            <h1>Temukan Gaya Terbaikmu</h1>
            <p>Koleksi baju terbaru dengan kualitas premium dan harga terjangkau</p>
            <a href="#products" class="btn">Lihat Produk</a>
        </div>
    </section>

    <section id="products" class="section">
        <div class="container">
            <h2 class="section-title">Produk Terbaru</h2>
            <div class="products">
                {{range .}}
                <div class="product-card">
                    <img src="{{.Image}}" alt="{{.Name}}" class="product-image">
                    <div class="product-info">
                        <h3 class="product-name">{{.Name}}</h3>
                        <div class="product-price">Rp {{printf "%.0f" .Price}}</div>
                        <p class="product-desc">{{.Desc}}</p>
                        <a href="#" class="btn">Beli Sekarang</a>
                    </div>
                </div>
                {{end}}
            </div>
        </div>
    </section>

    <footer>
        <div class="container">
            <p>&copy; 2025 TokoBajuKu. Semua hak dilindungi.</p>
        </div>
    </footer>
</body>
</html>
`
	tmplParsed := template.Must(template.New("home").Parse(tmpl))
	tmplParsed.Execute(w, products)
}

func main() {
	// Menyajikan file statis seperti gambar
	http.Handle("/images/", http.StripPrefix("/images/", http.FileServer(http.Dir("images/"))))
	
	// Handler untuk halaman utama
	http.HandleFunc("/", homeHandler)
	
	// Jalankan server di port 8080
	log.Println("Server berjalan di http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}