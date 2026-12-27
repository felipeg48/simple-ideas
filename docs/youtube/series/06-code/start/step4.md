
```python id=tip window=mac title="tips.py" theme=night backdrop=dusk numbers step="Nobody divides by zero" hl=5-6
def tip(bill, percent=15):
    return bill * percent / 100

def share(bill, people, percent=15):
    if people < 1:
        raise ValueError("someone has to pay")
    total = bill + tip(bill, percent)
    return round(total / people, 2)
```
<!-- callout: 5 Somebody has to pay. -->
