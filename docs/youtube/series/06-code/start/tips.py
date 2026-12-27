def tip(bill, percent=15):
    return bill * percent / 100

def share(bill, people, percent=15):
    if people < 1:
        raise ValueError("someone has to pay")
    total = bill + tip(bill, percent)
    return round(total / people, 2)

if __name__ == "__main__":
    print(share(84, 3))
