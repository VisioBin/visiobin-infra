# IoT Simulator

Pengganti Raspberry Pi + ESP32 untuk menguji backend dan dashboard tanpa hardware.
Simulator login sebagai admin, mengambil bin pertama beserta `api_key`, lalu mengirim
telemetry dan klasifikasi berkala.

## Menjalankan (lokal)

```bash
go run . -url http://localhost:8082/api/v1 -interval 5s -scenario default
```

## Menjalankan (Docker)

```bash
docker compose --profile simulator up -d simulator
```

Variabel: `SIMULATOR_API_URL`, `SIMULATOR_INTERVAL`, `SIMULATOR_USER`,
`SIMULATOR_PASSWORD`, `SIMULATOR_SCENARIO`.

## Skenario

| Nilai | Perilaku |
|---|---|
| `default` | level naik-turun 5–8%, gas 8–20 ppm |
| `filling` | level naik 1.5% tiap interval sampai 95% |
| `gas` | level lambat, gas 60–100 ppm (memicu alert) |
| `mixed` | level naik 0.8%, gas normal |

Klasifikasi dikirim tiap 3 pembacaan (acak organic/inorganic, confidence 0.86–0.99).
