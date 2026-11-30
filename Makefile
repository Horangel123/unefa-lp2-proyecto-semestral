.PHONY: help lab1 lab2 lab4 clean
help:
	@echo "Usa: make lab1 | lab2 | lab4. Ejercicio 3 requiere npm en cada subcarpeta."
lab1:
	$(MAKE) -C lab1_memoria_y_complejidad all
lab2:
	$(MAKE) -C lab2_arquitectura_hexagonal all
lab4:
	$(MAKE) -C lab4_backend_poliglota all
clean:
	$(MAKE) -C lab1_memoria_y_complejidad clean
	$(MAKE) -C lab4_backend_poliglota clean
