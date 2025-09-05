# scanner-graphql

Herramienta de pruebas de estrés para endpoints **GraphQL**, inspirada en Autocannon.  
Permite enviar múltiples requests concurrentes, medir latencias, RPS, códigos HTTP, y generar reportes en CSV.

---

## ⚡ Características

- Soporta **queries y mutations** de GraphQL.
- Permite pasar **variables JSON** dinámicamente.
- Soporta **token de autenticación** (opcional).
- Concurrencia configurable (`--connections`).
- Duración configurable (`--duration`).
- Genera **reporte en consola** y **CSV automático** con métricas por request.

---

## 🛠️ Compilación

### Linux / Mac

```bash
git clone https://github.com/tuusuario/scanner-graphql.git
cd scanner-graphql
go build -o graphql-loadtest main.go
```
