
import json
import os
import time
import uuid
from datetime import datetime, timezone

import httpx
from confluent_kafka import Producer
from dotenv import load_dotenv

load_dotenv()

API_URL = os.getenv("API_URL", "http://localhost:8080")
KAFKA_BROKERS = os.getenv("KAFKA_BROKERS", "127.0.0.1:9092")
JOB_TOPIC = os.getenv("KAFKA_JOB_TOPIC", "job.events")
TECHNICIAN_TOPIC = os.getenv("KAFKA_TECHNICIAN_TOPIC", "technician.events")


def resolve_refs(text, refs):
    for name, value in refs.items():
        text = text.replace("{" + name + "}", value)
    return text


def wait_for_status(client, condition, refs):
    endpoint = resolve_refs(condition["endpoint"], refs)
    status = condition["status"]
    timeout = condition["timeout_ms"] / 1000
    deadline = time.monotonic() + timeout

    while time.monotonic() < deadline:
        response = client.get(endpoint)
        response.raise_for_status()

        if response.json()["status"] == status:
            return True

        time.sleep(1)

    return False


def send_event(producer, topic, event_type, data, event_id=None):
    event = {
        "eventId": event_id or str(uuid.uuid4()),
        "eventType": event_type,
        "occurredAt": datetime.now(timezone.utc).isoformat(),
        "data": data,
    }

    def delivery_report(error, message):
        if error:
            print(f"Error Kafka: {error}")
        else:
            print(f"Kafka: {event_type} enviado correctamente")

    print(f"Topic: {topic}")
    print(json.dumps(event, indent=2))

    producer.produce(
        topic,
        value=json.dumps(event).encode("utf-8"),
        callback=delivery_report,
    )

    if producer.flush(10) != 0:
        raise RuntimeError("Kafka: mensajes pendientes de envío")


def main():
    with open("dispatch_demo.json", encoding="utf-8") as file:
        operations = json.load(file)

    refs = {}

    producer = Producer({
        "bootstrap.servers": KAFKA_BROKERS,
        "broker.address.family": "v4"
    })

    try:
        with httpx.Client(base_url=API_URL, timeout=10) as client:

            for index, operation in enumerate(operations, start=1):

                time.sleep(operation.get("delay_ms", 0) / 1000)

                method = operation["method"]

                body = operation.get("body")
                if body is not None:
                    body = json.loads(resolve_refs(json.dumps(body), refs))

                print(f"\n[{index}/{len(operations)}] {method}")

                # Esperar al estado necesario antes de continuar
                if "wait_for" in operation:
                    if not wait_for_status(client, operation["wait_for"], refs):
                        print("Timeout: operación omitida")
                        continue

                # Operaciones Kafka
                if method == "KAFKA":
                    topic = operation["topic"]

                    if topic == "job.events":
                        send_event(
                            producer,
                            JOB_TOPIC,
                            "job.created",
                            {
                                "latitude": body["latitude"],
                                "longitude": body["longitude"],
                                "requiredTechnicians": body["required_technicians"],
                            },
                            event_id=body.get("id"),
                        )

                    elif topic == "technician.events":
                        send_event(
                            producer,
                            TECHNICIAN_TOPIC,
                            "technician.unavailable",
                            {
                                "technicianId": body["technician_id"],
                            },
                        )

                    else:
                        raise ValueError(f"Topic desconocido: {topic}")

                    continue

                # Operaciones HTTP
                endpoint = resolve_refs(operation["endpoint"], refs)

                response = client.request(
                    method,
                    endpoint,
                    json=body,
                )

                print(f"{method} {endpoint}: {response.status_code}")

                response.raise_for_status()

                # Guardar el ID generado por el servidor
                if "ref" in operation:
                    refs[operation["ref"]] = response.json()["id"]

                if response.text:
                    print(response.text)

    finally:
        producer.flush(10)


if __name__ == "__main__":
    main()
