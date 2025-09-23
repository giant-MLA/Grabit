from fastapi import FastAPI, HTTPException
import qrcode
import io
import base64
from pydantic import BaseModel

app = FastAPI()

class QRRequest(BaseModel):
    order_id: str
    amount: float

@app.post("/generate-qr")
async def generate_qr(request: QRRequest):
    # Generate QR code with order ID and amount
    qr_data = f"OrderID: {request.order_id}, Amount: {request.amount}"
    qr = qrcode.QRCode(
        version=1,
        error_correction=qrcode.constants.ERROR_CORRECT_LEVEL_H,
        box_size=10,
        border=4,
    )
    qr.add_data(qr_data)
    qr.make(fit=True)

    # Create image
    img = qr.make_image(fill_color="black", back_color="white")
    buffered = io.BytesIO()
    img.save(buffered, format="PNG")
    img_str = base64.b64encode(buffered.getvalue()).decode()

    return {"qr_code": img_str, "order_id": request.order_id}

# Temporary for testing
if __name__ == "__main__":
    import uvicorn
    uvicorn.run(app, host="0.0.0.0", port=8000)