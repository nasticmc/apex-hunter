// Cache only the public instrument shell. Never store telemetry or credentials.
const cacheName='ah-dash-v1'
const shell=['./','./192.png','./512.png','./app.webmanifest'].map(p=>new URL(p,self.location).href)
self.addEventListener('install',event=>event.waitUntil((async()=>{
 const cache=await caches.open(cacheName)
 await cache.addAll(shell)
 await self.skipWaiting()
})()))
self.addEventListener('activate',event=>event.waitUntil(self.clients.claim()))
self.addEventListener('fetch',event=>{
 const request=event.request
 if(request.method!=='GET'||!shell.includes(request.url))return
 event.respondWith((async()=>{
  const cache=await caches.open(cacheName)
  try{
   const response=await fetch(request)
   if(response.ok)await cache.put(request,response.clone())
   return response
  }catch(error){return await cache.match(request)||Response.error()}
 })())
})
