def main():
    print("before")
    resp = http_get("http://127.0.0.1:1/")
    print("after:", resp["status"])

main()
