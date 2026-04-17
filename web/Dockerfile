FROM mcr.microsoft.com/dotnet/sdk:8.0 AS build
WORKDIR /src

COPY telephone_directory_web/PhoneDirectoryBlazor/PhoneDirectoryBlazor.csproj ./PhoneDirectoryBlazor/
RUN dotnet restore ./PhoneDirectoryBlazor/PhoneDirectoryBlazor.csproj

COPY telephone_directory_web/ ./PhoneDirectoryBlazor/
WORKDIR /src/PhoneDirectoryBlazor

RUN dotnet publish -c Release -o /app/publish \
    /p:UseAppHost=false \
    /p:BlazorWebAssemblyLoadAllGlobalizationData=true

FROM nginx:alpine-slim
COPY nginx.conf /etc/nginx/nginx.conf
COPY --from=build /app/publish/wwwroot /usr/share/nginx/html

EXPOSE 80
CMD ["nginx", "-g", "daemon off;"]