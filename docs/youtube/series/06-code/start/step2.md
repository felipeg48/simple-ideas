
```python id=tip window=mac title="tips.py" theme=night backdrop=dusk numbers step="Choose the percent" hl=1
def tip(bill, percent=15):
    return bill * percent / 100
```
<!-- callout: 1 Fifteen, unless you say otherwise. -->

```python id=tip window=mac title="tips.py" theme=night backdrop=dusk numbers step="Split the bill" hl=4-6
def tip(bill, percent=15):
    return bill * percent / 100

def share(bill, people, percent=15):
    total = bill + tip(bill, percent)
    return round(total / people, 2)
```
<!-- callout: 6 Rounded to the cent. -->
