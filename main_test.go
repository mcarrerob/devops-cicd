package main

import (
    "net/http"
    "net/http/httptest"
    "strings"
    "testing"
)

func TestHomeHandler(t *testing.T) {

    req := httptest.NewRequest("GET", "/", nil)

    recorder := httptest.NewRecorder()

    homeHandler(recorder, req)

    if recorder.Code != http.StatusOK {
        t.Errorf(
            "Esperado 200, recibido %d",
            recorder.Code,
        )
    }

    if !strings.Contains(recorder.Body.String(), "OK") {
        t.Error("La respuesta no contiene OK")
    }
}