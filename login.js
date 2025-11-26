fetch('https://playwright.stokbro.net/login', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({
    email: 'wasturaka@gmail.com',
    password: 'Rubiksfreak1*'
  })
})
.then(response => response.json())
.then(data => console.log(data))
.catch(error => console.error('Error:', error));