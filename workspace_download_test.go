package main

import (
 "bytes"
 "encoding/json"
 "image"
 "image/color"
 "image/png"
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "sync"
 "sync/atomic"
 "testing"
)

func workspaceDownloadPNG(t *testing.T, shade uint8) []byte {
 t.Helper()
 im:=image.NewRGBA(image.Rect(0,0,3,3));im.Set(0,0,color.RGBA{R:shade,A:255})
 var b bytes.Buffer;if err:=png.Encode(&b,im);err!=nil{t.Fatal(err)};return b.Bytes()
}

func TestWorkspaceDownloadAppliesOriginalAndRegistersLocal(t *testing.T){
 original,preview:=workspaceDownloadPNG(t,200),workspaceDownloadPNG(t,10)
 var previewHits atomic.Int32
 var server *httptest.Server
 server=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  switch r.URL.Path {
  case "/4668": _=json.NewEncoder(w).Encode(map[string]any{"code":0,"data":map[string]any{"detail":map[string]string{"cos_url":server.URL+"/original","preview_url":server.URL+"/preview"}}})
  case "/original":_,_=w.Write(original)
  case "/preview":previewHits.Add(1);_,_=w.Write(preview)
  default:http.NotFound(w,r)
  }
 }));defer server.Close()
 g:=workspaceTestGallery(t)
 var err error;g.library,err=openLocalLibrary(t.TempDir(),nil);if err!=nil{t.Fatal(err)}
 latest:=t.TempDir();if err=g.library.SelectDirectory(latest);err!=nil{t.Fatal(err)}
 client:=NewOnlineClient();client.BaseURL=server.URL+"/"
 g.downloads=NewDownloadManager(client,t.TempDir(),t.TempDir())
 applied:=make(chan string,1);g.apply=func(path string)error{applied<-path;return nil}
 driver:=workspaceTestDriver(t,g)
 g.startOnlineDownload(OnlineItem{ID:"51",Title:"original",Type:2},true)
 waitWorkspace(t,driver,func()bool{return g.active!=""&&!g.applying})
 path:=<-applied
 contents,err:=os.ReadFile(path);if err!=nil{t.Fatal(err)}
 if !bytes.Equal(contents,original)||bytes.Equal(contents,preview)||previewHits.Load()!=0{t.Fatal("wallpaper did not use original content")}
 if filepath.Ext(path)!=".png"{t.Fatal("original format not retained")}
 registered:=g.library.Snapshot("@downloads")
 if len(registered)!=1||registered[0].path!=path||len(g.pictures)!=1{t.Fatal("download not registered in local gallery")}
 if g.library.Settings().LatestDirectory!=latest{t.Fatal("download changed latest watched directory")}
}
