package handler

import (
  "encoding/json"
  "net/http"
  "time"
)

type DispatchRequest struct { Action string `json:"action"`; Stage string `json:"stage"`; Score int `json:"score"`; Player string `json:"player"` }
type DispatchResponse struct { OK bool `json:"ok"`; Action string `json:"action"`; ServerTime string `json:"serverTime"`; Message string `json:"message"` }

func Handler(w http.ResponseWriter, r *http.Request) {
  w.Header().Set("Content-Type","application/json")
  w.Header().Set("Cache-Control","no-store")
  if r.Method == http.MethodOptions { w.Header().Set("Access-Control-Allow-Origin","*"); w.Header().Set("Access-Control-Allow-Methods","POST, OPTIONS"); w.WriteHeader(http.StatusNoContent); return }
  if r.Method != http.MethodPost { w.WriteHeader(http.StatusMethodNotAllowed); _=json.NewEncoder(w).Encode(DispatchResponse{OK:false,Message:"POST required"}); return }
  var req DispatchRequest
  if err:=json.NewDecoder(http.MaxBytesReader(w,r.Body,1<<20)).Decode(&req); err!=nil { w.WriteHeader(http.StatusBadRequest); _=json.NewEncoder(w).Encode(DispatchResponse{OK:false,Message:"Invalid JSON payload"}); return }
  if req.Action!="health" && req.Action!="submit-score" && req.Action!="route" { w.WriteHeader(http.StatusBadRequest); _=json.NewEncoder(w).Encode(DispatchResponse{OK:false,Message:"Unsupported action"}); return }
  _=json.NewEncoder(w).Encode(DispatchResponse{OK:true,Action:req.Action,ServerTime:time.Now().UTC().Format(time.RFC3339),Message:"Request validated; leaderboard persistence is not configured."})
}
