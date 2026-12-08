def main():
    if trigger == None:
        print("no trigger payload; nothing to do")
        return
    print("event:", trigger.get("event", "unknown"))
    print("repo:", trigger.get("repo", "unknown"))

main()
