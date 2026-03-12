import streamlit as st
import requests

API_URL = "http://localhost:8080/convert"

st.set_page_config(page_title="Universal Unit Converter", layout="centered")

st.title("Universal Unit Converter")

# Categories mirrored from Go registry
categories = {

    "Length": [
        "meter","kilometer","mile","foot","inch",
        "decimeter","centimeter","millimeter","micrometer",
        "nanometer","picometer","femtometer","attometer",
        "astronomical_unit","lightyear","parsec",
        "kiloparsec","megaparsec","gigaparsec",
        "cubit","span","handbreadth","finger","reed","stadion"
    ],

    "Mass": [
        "kilogram","gram","pound",
        "milligram","microgram","nanogram",
        "picogram","femtogram","attogram",
        "carat","grain",
        "gerah","shekel","mina","talent"
    ],

    "Time": [
        "second","millisecond","microsecond","nanosecond",
        "picosecond","femtosecond","attosecond",
        "minute","hour","day","week","month","year"
    ],

    "Temperature": [
        "kelvin","celsius","fahrenheit","rankine"
    ],

    "Speed": [
        "mps","kph","mph","knot"
    ],

    "Force": [
        "newton","pound_force"
    ],

    "Energy": [
        "joule","kJ","btu"
    ],

    "Pressure": [
        "pascal","bar","psi"
    ],

    "Volume": [
        "cubic_meter","liter","milliliter",
        "cubic_inch","cubic_foot","cubic_yard",
        "us_gallon","uk_gallon",
        "us_quart","uk_quart",
        "us_pint","uk_pint",
        "log","cab","omer","seah","ephah","bath","homer"
    ],

    "Angle": [
        "radian","degree","arcminute","arcsecond",
        "gradian","turn"
    ],

    "Area": [
        "square_meter","square_kilometer","square_mile",
        "square_yard","square_foot","square_inch",
        "acre","hectare",
        "square_decimeter","square_centimeter",
        "square_millimeter","square_micrometer",
        "square_nanometer","square_picometer",
        "yoke"
    ],

    "Power": [
        "watt","kilowatt","megawatt","gigawatt",
        "horsepower","btu_per_hour"
    ],

    "Frequency": [
        "hertz","kilohertz","megahertz",
        "gigahertz","rpm"
    ],

    "Electric Current": [
        "ampere","milliampere","microampere","kiloampere"
    ],

    "Voltage": [
        "volt","millivolt","kilovolt"
    ],

    "Resistance": [
        "ohm","kiloohm","megaohm"
    ],

    "Capacitance": [
        "farad","microfarad","nanofarad"
    ],

    "Inductance": [
        "henry","millihenry"
    ],

    "Magnetic Flux": [
        "weber"
    ],

    "Magnetic Field": [
        "tesla","gauss"
    ]
}

# Category selection
category = st.selectbox(
    "Category",
    list(categories.keys()),
    index=0
)

units = categories[category]

col1, col2 = st.columns(2)

with col1:
    from_unit = st.selectbox(
        "From Unit",
        units,
        index=0
    )

# Prevent selecting the same unit
to_units = [u for u in units if u != from_unit]

with col2:
    to_unit = st.selectbox(
        "To Unit",
        to_units,
        index=0
    )

value = st.number_input("Value", value=1.0)

if st.button("Convert"):

    payload = {
        "from": from_unit,
        "to": to_unit,
        "value": value
    }

    try:

        response = requests.post(API_URL, json=payload)

        if response.status_code == 200:

            data = response.json()
            result = data["result"]

            formatted_value = f"{value:g}"
            formatted_result = f"{result:.10g}"

            st.success(
                f"{formatted_value} {from_unit.capitalize()} = "
                f"{formatted_result} {to_unit}"
            )

        else:
            st.error(response.text)

    except Exception as e:
        st.error(f"API error: {e}")