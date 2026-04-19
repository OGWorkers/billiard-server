import requests
import json
import time

USERNAME = "petya"

COUNTRIES = ["KZ", "RU"]

ALLOWED_TYPES = {"PPLC", "PPLA", "PPLA2"}
MIN_POPULATION = 100000


def get_country_name(country_code):
    url = "http://api.geonames.org/countryInfoJSON"

    params = {
        "country": country_code,
        "username": USERNAME,
        "lang": "RU"
    }

    r = requests.get(url, params=params)
    data = r.json()

    geonames = data.get("geonames", [])
    if not geonames:
        return country_code

    return geonames[0].get("countryName", country_code)


def get_city_name(item):
    for alt in item.get("alternateNames", []):
        if alt.get("lang") == "ru":
            return alt.get("name")

    return item.get("name")


def fetch_cities(country_code):
    url = "http://api.geonames.org/searchJSON"

    params = {
        "country": country_code,
        "featureClass": "P",
        "orderby": "population",
        "maxRows": 1000,
        "username": USERNAME,
        "style": "FULL"
    }

    r = requests.get(url, params=params)
    data = r.json()

    cities = []

    for item in data.get("geonames", []):

        feature_code = item.get("fcode")
        population = int(item.get("population", 0))

        if feature_code not in ALLOWED_TYPES:
            continue

        if population < MIN_POPULATION:
            continue

        name = get_city_name(item)
        if name:
            cities.append(name)

    return sorted(set(cities))


def main():
    result = []

    for country in COUNTRIES:
        print(f"Fetching {country}...")

        try:
            result.append({
                "code": country,
                "name": get_country_name(country),
                "cities": fetch_cities(country)
            })
        except Exception as e:
            print(f"Error {country}: {e}")
            result.append({
                "code": country,
                "name": country,
                "cities": []
            })

        time.sleep(1)

    with open("countries_cities.json", "w", encoding="utf-8") as f:
        json.dump(result, f, ensure_ascii=False, indent=2)

    print("Done")


if __name__ == "__main__":
    main()