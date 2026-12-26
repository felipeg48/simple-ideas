
---

<!-- transition: cube -->
## Do it again, with a loop

```python id=loop title="loop.py" window=mac theme=night numbers step="Three times"
for n in range(3):
    print("Hip hip, hooray!")
```
<!-- callout: 1 range(3) counts 0, 1, 2 -->

```python id=loop title="loop.py" window=mac theme=night numbers step="Count down" hl=1-3
for n in range(3, 0, -1):
    print(n, "...")
print("Lift off!")
```
<!-- callout: 3 After the loop, once -->

Notes: A loop does something again and again. Here, three cheers. [CLICK] Now it counts down from three, and after the loop, once, lift off!
