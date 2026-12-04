<?php

use App\Models\User;
use Illuminate\Contracts\Console\Kernel;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Foundation\Application;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Schema;
use Spatie\Permission\Models\Permission;
use Spatie\Permission\Models\Role;
use Spatie\Permission\PermissionRegistrar;
use Spatie\Permission\PermissionServiceProvider;

[, $command, $database, $teams] = $argv + [null, null, null, 'off'];
$teams = $teams === 'teams';

$autoload = getenv('PERMISSION_PHP_AUTOLOAD') ?: __DIR__.'/vendor/autoload.php';
require $autoload;

set_exception_handler(function (Throwable $e) {
    fwrite(STDERR, $e->getMessage().PHP_EOL);
    exit(1);
});

$base = dirname($database);
@mkdir($base.'/bootstrap/cache', 0777, true);
@mkdir($base.'/storage/logs', 0777, true);
foreach ([
    'APP_KEY' => 'base64:'.base64_encode(str_repeat('k', 32)),
    'DB_CONNECTION' => 'sqlite',
    'DB_DATABASE' => $database,
    'CACHE_STORE' => 'database',
    'CACHE_PREFIX' => 'app-cache-',
] as $key => $value) {
    putenv("$key=$value");
    $_ENV[$key] = $_SERVER[$key] = $value;
}

$app = Application::configure(basePath: $base)->withProviders([PermissionServiceProvider::class])->create();
$app->make(Kernel::class)->bootstrap();
config(['permission.teams' => $teams]);
app(PermissionRegistrar::class)->initializeCache();
app(PermissionRegistrar::class)->teams = $teams;

eval('namespace App\Models; class User extends \Illuminate\Database\Eloquent\Model { use \Spatie\Permission\Traits\HasRoles; public $timestamps = false; protected $guarded = []; protected $guard_name = "web"; }');

$team = fn (?int $id) => app(PermissionRegistrar::class)->setPermissionsTeamId($id);

if ($command === 'seed') {
    Schema::create('users', function (Blueprint $table) {
        $table->id();
        $table->string('name');
    });
    Schema::create('cache', function (Blueprint $table) {
        $table->string('key')->primary();
        $table->mediumText('value');
        $table->integer('expiration');
    });
    (require dirname($autoload).'/spatie/laravel-permission/database/migrations/create_permission_tables.php.stub')->up();

    $names = ['view_any:article', 'view:article', 'update:article', 'delete:article', 'publish:article'];
    foreach ($names as $name) {
        Permission::create(['name' => $name, 'guard_name' => 'web']);
    }
    Permission::create(['name' => 'view_any:article', 'guard_name' => 'api']);
    foreach ([1 => 'first', 2 => 'second', 3 => 'third', 4 => 'fourth'] as $id => $name) {
        User::create(['id' => $id, 'name' => $name]);
    }

    if (! $teams) {
        Role::create(['name' => 'admin', 'guard_name' => 'web'])->givePermissionTo(['view_any:article', 'view:article', 'update:article', 'delete:article']);
        Role::create(['name' => 'editor', 'guard_name' => 'web'])->givePermissionTo(['view_any:article', 'view:article', 'update:article']);
        Role::create(['name' => 'support', 'guard_name' => 'web']);
        User::find(1)->assignRole('admin');
        User::find(2)->assignRole('editor');
        User::find(2)->givePermissionTo('delete:article');
        User::find(3)->givePermissionTo('view:article');
    } else {
        $team(null);
        Role::create(['name' => 'admin', 'guard_name' => 'web'])->givePermissionTo(['view_any:article', 'view:article', 'update:article', 'delete:article']);
        $team(1);
        Role::create(['name' => 'editor', 'guard_name' => 'web'])->givePermissionTo(['view_any:article', 'view:article', 'update:article']);
        $team(2);
        Role::create(['name' => 'editor', 'guard_name' => 'web'])->givePermissionTo(['view_any:article']);
        $team(1);
        User::find(1)->assignRole('admin');
        User::find(2)->assignRole('editor');
        $team(2);
        User::find(2)->assignRole('admin');
        User::find(3)->givePermissionTo('view:article');
    }

    app(PermissionRegistrar::class)->getPermissions();
    exit(0);
}

if ($command === 'inspect') {
    $result = [];
    foreach ($teams ? [1, 2] : [null] as $teamID) {
        $team($teamID);
        foreach (User::query()->orderBy('id')->get() as $user) {
            $user->unsetRelation('roles')->unsetRelation('permissions');
            $checks = [];
            foreach (Permission::query()->where('guard_name', 'web')->orderBy('id')->pluck('name') as $name) {
                $checks[$name] = $user->hasPermissionTo($name);
            }
            $result[] = [
                'team' => $teamID === null ? '' : (string) $teamID,
                'user' => (string) $user->id,
                'roles' => $user->getRoleNames()->sort()->values()->all(),
                'permissions' => $user->getAllPermissions()->pluck('name')->sort()->values()->all(),
                'checks' => $checks,
            ];
        }
    }
    echo json_encode($result, JSON_PRETTY_PRINT | JSON_UNESCAPED_SLASHES), PHP_EOL;
    exit(0);
}

if ($command === 'dump') {
    foreach (['permissions', 'roles', 'model_has_permissions', 'model_has_roles', 'role_has_permissions'] as $table) {
        foreach (DB::select("select sql from sqlite_master where tbl_name = ? and sql is not null order by type desc", [$table]) as $definition) {
            echo $definition->sql, ";\n";
        }
        foreach (DB::table($table)->get() as $row) {
            $values = array_map(fn ($value) => match (true) {
                $value === null => 'NULL',
                is_int($value) => (string) $value,
                default => DB::getPdo()->quote($value),
            }, (array) $row);
            echo "INSERT INTO \"$table\" VALUES (", implode(', ', $values), ");\n";
        }
    }
    exit(0);
}

fwrite(STDERR, "usage: php harness.php seed|inspect|dump <database> [teams]\n");
exit(1);
