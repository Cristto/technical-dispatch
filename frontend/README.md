# Technical Dispatch Frontend

Node 22.12+ recomendado. Ejecutar `npm install` y `npm run dev`. Por defecto usa datos ficticios (16 técnicos, 11 trabajos, 23 asignaciones). El mapa necesita internet para cargar teselas CARTO/OpenStreetMap.

Para conectar el backend: copiar `.env.example` a `.env` y poner `VITE_DEMO=false`. El proxy de Vite reenvía `/api` a `http://localhost:8080`, eliminando el prefijo. Reiniciar Vite. Se esperan respuestas `{technicians: [...]}`, `{jobs: [...]}`, `{assignments: [...]}`. Para producción configurar `VITE_API_URL` y CORS o proxy inverso.

Cada feature tiene sus tipos, consulta y componentes. TanStack Query refresca los tres endpoints cada 3 segundos; Zustand guarda navegación y filtro visual del histórico. Las líneas del mapa representan relaciones, no rutas reales. Actividad reciente se deriva de las fechas de asignación/liberación; no es un consumidor Kafka. No se incluyen controles de arranque/parada del simulador porque no se ha definido una API para ello.

`npm run build` comprueba TypeScript y genera `dist`.
