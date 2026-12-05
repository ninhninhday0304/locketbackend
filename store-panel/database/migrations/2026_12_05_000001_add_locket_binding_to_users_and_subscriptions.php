<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

class AddLocketBindingToUsersAndSubscriptions extends Migration
{
    public function up()
    {
        if (Schema::hasTable('v2_user')) {
            Schema::table('v2_user', function (Blueprint $table) {
                if (!Schema::hasColumn('v2_user', 'locket_username')) {
                    $table->string('locket_username', 64)->nullable()->index();
                }
                if (!Schema::hasColumn('v2_user', 'locket_uid')) {
                    $table->string('locket_uid', 128)->nullable();
                }
                if (!Schema::hasColumn('v2_user', 'locket_avatar')) {
                    $table->string('locket_avatar', 512)->nullable();
                }
                if (!Schema::hasColumn('v2_user', 'locket_locked_at')) {
                    $table->integer('locket_locked_at')->nullable();
                }
            });
        }

        if (Schema::hasTable('v2_user_subscription')) {
            Schema::table('v2_user_subscription', function (Blueprint $table) {
                if (!Schema::hasColumn('v2_user_subscription', 'locket_paused')) {
                    $table->tinyInteger('locket_paused')->default(0);
                }
            });
        }
    }

    public function down()
    {
        if (Schema::hasTable('v2_user')) {
            Schema::table('v2_user', function (Blueprint $table) {
                foreach (['locket_username', 'locket_uid', 'locket_avatar', 'locket_locked_at'] as $col) {
                    if (Schema::hasColumn('v2_user', $col)) {
                        $table->dropColumn($col);
                    }
                }
            });
        }
        if (Schema::hasTable('v2_user_subscription')) {
            Schema::table('v2_user_subscription', function (Blueprint $table) {
                if (Schema::hasColumn('v2_user_subscription', 'locket_paused')) {
                    $table->dropColumn('locket_paused');
                }
            });
        }
    }
}
