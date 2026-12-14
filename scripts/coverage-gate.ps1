param(
    [Parameter(Mandatory = $true)][string]$Profile,
    [Parameter(Mandatory = $true)][string]$Inventory,
    [Parameter(Mandatory = $true)][string[]]$Package
)

$args = @("run", "./internal/coveragegate", "-profile", $Profile, "-inventory", $Inventory, "-threshold", "85")
foreach ($spec in $Package) { $args += @("-package", $spec) }
& go -C backend @args
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
