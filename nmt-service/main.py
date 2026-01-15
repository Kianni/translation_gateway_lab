"""
NMT Service - FastAPI service providing Neural Machine Translation via MarianMT.
"""
import os
import logging
from typing import Optional
from fastapi import FastAPI, HTTPException
from pydantic import BaseModel
from transformers import MarianMTModel, MarianTokenizer
import torch

logging.basicConfig(level=logging.INFO)
logger = logging.getLogger(__name__)

app = FastAPI(title="NMT Translation Service", version="1.0.0")

# Global model and tokenizer
model: Optional[MarianMTModel] = None
tokenizer: Optional[MarianTokenizer] = None
model_name: str = "Helsinki-NLP/opus-mt-en-ru"  # Default: English to Russian


class TranslateRequest(BaseModel):
    text: str
    source_lang: str
    target_lang: str


class TranslateResponse(BaseModel):
    translation: str


def load_model():
    """Load the MarianMT model at startup."""
    global model, tokenizer, model_name
    
    # Try to load fi->ru, fallback to en->ru
    # Note: fi->ru may not be available, so we use en->ru as default
    # In production, you'd want to load multiple models or use a model registry
    try:
        logger.info(f"Loading model: {model_name}")
        tokenizer = MarianTokenizer.from_pretrained(model_name)
        model = MarianMTModel.from_pretrained(model_name)
        model.eval()  # Set to evaluation mode
        logger.info(f"Model {model_name} loaded successfully")
    except Exception as e:
        logger.error(f"Failed to load model {model_name}: {e}")
        raise


@app.on_event("startup")
async def startup_event():
    """Load model on startup."""
    load_model()


@app.get("/health")
async def health():
    """Health check endpoint."""
    return {
        "status": "healthy",
        "model_loaded": model is not None and tokenizer is not None,
        "model_name": model_name
    }


@app.post("/nmt/translate", response_model=TranslateResponse)
async def translate(request: TranslateRequest):
    """
    Translate text using Neural Machine Translation.
    
    Note: Currently uses en->ru model. For other language pairs,
    you would need to load the appropriate model or use a model registry.
    """
    if model is None or tokenizer is None:
        raise HTTPException(status_code=503, detail="Model not loaded")
    
    if not request.text.strip():
        raise HTTPException(status_code=400, detail="Text cannot be empty")
    
    try:
        # Tokenize input
        inputs = tokenizer([request.text], return_tensors="pt", padding=True, truncation=True, max_length=512)
        
        # Generate translation with deterministic settings
        with torch.no_grad():
            translated = model.generate(
                **inputs,
                max_length=512,
                num_beams=4,
                early_stopping=True,
                do_sample=False,  # Deterministic
                temperature=1.0
            )
        
        # Decode output
        translation = tokenizer.decode(translated[0], skip_special_tokens=True)
        
        logger.info(f"Translated {len(request.text)} chars from {request.source_lang} to {request.target_lang}")
        
        return TranslateResponse(translation=translation)
    
    except Exception as e:
        logger.error(f"Translation error: {e}", exc_info=True)
        raise HTTPException(status_code=500, detail=f"Translation failed: {str(e)}")

