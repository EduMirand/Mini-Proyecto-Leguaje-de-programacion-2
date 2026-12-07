from fastapi import FastAPI
from pydantic import BaseModel, Field

app = FastAPI(
    title="Mi primera api papu",
    description="Api hecha por Victor y Eduardo",
    version="a1.0.0",
)


class Item(BaseModel):
    nombre: str = Field(..., example="Victor")
    altura: float = Field(..., example=1.75)
    peso: float = Field(..., example=70.0)


db: list[Item] = []
contador = 0


@app.get("/")
def inicio():
    return {"mensaje": "Hola mundo"}


@app.get("/personas/{nombre}")
def obtener_persona(nombre: str):
    return {"nombre": nombre, "mensaje": "Hola persona"}


@app.post("/personas/")
def crear_persona(item: Item):
    global contador
    contador += 1
    db.append(item)
    return {
        "id": contador,
        "nombre": item.nombre,
        "altura": item.altura,
        "peso": item.peso,
        "mensaje": "Persona creada",
    }