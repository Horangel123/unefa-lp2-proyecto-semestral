<?php
declare(strict_types=1);

enum TipoRed: string
{
    case CUATRO_G = '4G';
    case CINCO_G = '5G';
    case FIBRA = 'FIBRA';
}

readonly class MotorTarifas
{
    /** @var array<string, int> Tarifas en centavos por MB. */
    private array $tarifas;

    public function __construct()
    {
        $this->tarifas = [
            TipoRed::CUATRO_G->value => 12,
            TipoRed::CINCO_G->value => 8,
            TipoRed::FIBRA->value => 5,
        ];
    }

    public function calcular(TipoRed $tipoRed, int $consumoMb): int
    {
        if ($consumoMb < 0) {
            throw new InvalidArgumentException('El consumo no puede ser negativo.');
        }
        $tarifa = match ($tipoRed) {
            TipoRed::CUATRO_G => $this->tarifas[TipoRed::CUATRO_G->value],
            TipoRed::CINCO_G => $this->tarifas[TipoRed::CINCO_G->value],
            TipoRed::FIBRA => $this->tarifas[TipoRed::FIBRA->value],
        };
        return $tarifa * $consumoMb;
    }

    public function describir(TipoRed $tipoRed): string
    {
        return match ($tipoRed) {
            TipoRed::CUATRO_G => 'Red móvil 4G',
            TipoRed::CINCO_G => 'Red móvil 5G',
            TipoRed::FIBRA => 'Conexión de fibra óptica',
        };
    }
}

$motor = new MotorTarifas();
$consumos = [
    ['tipo' => TipoRed::CUATRO_G, 'mb' => 1200],
    ['tipo' => TipoRed::CINCO_G, 'mb' => 2500],
    ['tipo' => TipoRed::FIBRA, 'mb' => 5000],
];
echo "=== MOTOR DE TARIFAS PHP 8.3 ===\n";
foreach ($consumos as $consumo) {
    $centavos = $motor->calcular($consumo['tipo'], $consumo['mb']);
    printf("%s | Consumo: %d MB | Total: %d centavos (%.2f unidades monetarias)\n",
        $motor->describir($consumo['tipo']), $consumo['mb'], $centavos, $centavos / 100);
}
