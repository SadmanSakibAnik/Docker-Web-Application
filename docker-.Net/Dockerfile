# Stage 1: Build
FROM mcr.microsoft.com/dotnet/sdk:8.0 AS build
WORKDIR /app

# Copy only .csproj file and restore
COPY webapp/*.csproj ./webapp/
RUN dotnet restore ./webapp/DevopsWebApp.csproj

# Copy the rest of the source code
COPY . .

# Publish
RUN dotnet publish ./webapp/DevopsWebApp.csproj -c Release -o out

# Stage 2: Run
FROM mcr.microsoft.com/dotnet/aspnet:8.0
WORKDIR /app
COPY --from=build /app/out .
EXPOSE 80
ENTRYPOINT ["dotnet", "DevopsWebApp.dll"]
