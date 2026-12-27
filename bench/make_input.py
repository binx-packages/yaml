"""Writes the input of the benchmarks: made-up cafés of Montreal.

    python3 bench/make_input.py    # bench/cafes.yaml, 350 KB
"""
import json
import random

random.seed(27)
streets = ["rue Saint-Denis", "avenue du Mont-Royal", "rue Sainte-Catherine", "boulevard Saint-Laurent", "rue Bernard", "avenue Laurier"]
names = ["Café du Parc", "Le Petit Train", "Café Rosemont", "Chez Lili: espresso", "Brûlerie du Canal", "Au Coin #3"]
drinks = ["latte", "espresso", "allongé", "cappuccino", "thé vert", "chocolat chaud"]

rows = ["# Made-up cafés, written by make_input.py.", "defaults: &defaults", "  open: true", "  taxes: [5.0, 9.975]", "", "cafes:"]
for i in range(700):
    name, street = random.choice(names), random.choice(streets)
    cafe = {
        "id": i + 1, "name": f"{name} {i + 1}", "street": f"{random.randint(1, 6000)} {street}", "city": "Montréal",
        "lat": round(45.4 + random.random() / 5, 6), "seats": random.randint(8, 90), "open": True, "taxes": [5.0, 9.975],
        "note": f"Ring the bell twice.\nAsk for table {i % 12 + 1}.\n",
        "menu": [{"item": random.choice(drinks), "cents": random.randint(250, 900), "hot": random.random() < 0.8} for _ in range(random.randint(2, 6))],
    }
    quoted = json.dumps(cafe["name"], ensure_ascii=False) if "#" in name or ":" in name else cafe["name"]
    rows += [
        f"  # Café number {i + 1}", "  - <<: *defaults" if i % 2 else f"  - open: true", f"    id: {i + 1}", f"    name: {quoted}", f"    street: {cafe['street']}",
        f"    city: 'Montréal'", f"    lat: {cafe['lat']}", f"    seats: {cafe['seats']}  # inside",
    ]
    if i % 2 == 0:
        rows.append("    taxes: [5.0, 9.975]")
    rows += ["    note: |", "      Ring the bell twice.", f"      Ask for table {i % 12 + 1}.", "    menu:"]
    for m in cafe["menu"]:
        rows += [f"      - item: {m['item']}", f"        cents: {m['cents']}", f"        hot: {'true' if m['hot'] else 'false'}"]

with open("bench/cafes.yaml", "w", encoding="utf-8") as f:
    f.write("\n".join(rows) + "\n")
