fetch('https://playwright.stokbro.net/download', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({
    url: 'https://www.freepik.com/free-vector/realistic-juice-collection-packaging_21887979.htm#fromView=search&page=1&position=22&uuid=80408c39-cb51-4dc5-8188-5686ff3ab71e&query=bottle',
    email: 'hotland@hotland.com'
  })
})
.then(response => response.json())
.then(data => console.log(data));