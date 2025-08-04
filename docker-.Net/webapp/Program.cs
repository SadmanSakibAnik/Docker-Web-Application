var builder = WebApplication.CreateBuilder(args);
var app = builder.Build();

app.MapGet("/", () => Results.Content("""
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
""", "text/html"));

app.Run();
