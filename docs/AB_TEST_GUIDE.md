# Pruebas de estres, puedes cambiar los parametros

ab -n 500 -c 100 -k    
    -p test.json    
    -T "application/json"    
    -H "Host: cliente-a.localhost:8000"    
    -H "Authorization: Bearer TU_TOKEN_AQUI"    
    http://127.0.0.1:8000/query