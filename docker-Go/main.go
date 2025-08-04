package main

import (
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `
		<html>
		<head>
			<style>
				body {
					background-color: black;
					color: white;
					font-weight: bold;
					font-size: 24px;
					display: flex;
					justify-content: center;
					align-items: center;
					height: 100vh;
					margin: 0;
				}
			</style>
		</head>
		<body>
			hello from devops
		</body>
		</html>
		`)
	})

	http.ListenAndServe(":8080", nil)
}
