import redis
import os
import time

def main():
    proxy_addr = os.environ.get("REDIS_PROXY_ADDR", "localhost:16379")
    host, port = proxy_addr.split(":")
    
    print(f"Connecting to redis-proxy at {proxy_addr}...")
    
    try:
        r = redis.Redis(host=host, port=int(port), decode_responses=True)
        pong = r.ping()
        print(f"Connected to redis-proxy: {pong}")
    except redis.exceptions.ConnectionError as e:
        print(f"Failed to connect to redis-proxy: {e}")
        return

    stream_name = "python-client-stream"
    last_id = "0-0"  # Start from the beginning

    print(f"\n--- Waiting for messages on stream '{stream_name}' (press Ctrl+C to exit) ---")

    try:
        while True:
            try:
                response = r.xread({stream_name: last_id}, count=1, block=5000)
                if response:
                    for stream, messages in response:
                        for message_id, values in messages:
                            print("Received message:")
                            print(f"  Stream: {stream}")
                            print(f"  ID: {message_id}")
                            print(f"  Values: {values}")
                            last_id = message_id
            except redis.exceptions.RedisError as e:
                print(f"XREAD failed: {e}")
                time.sleep(1) # Wait a bit before retrying

    except KeyboardInterrupt:
        print("\nReceived interrupt, shutting down...")
    finally:
        print("Client shut down.")

if __name__ == "__main__":
    main()
