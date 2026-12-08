<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration {
    public function up(): void
    {
        Schema::create('tribes', function (Blueprint $table) {
            $table->id();
            $table->string('name');
            $table->text('description')->nullable();
            $table->string('invite_code')->unique();
            $table->foreignId('owner_id')->constrained('users')->onDelete('cascade');
            $table->timestamps();
        });

        Schema::create('challenges', function (Blueprint $table) {
            $table->id();
            $table->string('title');
            $table->text('description')->nullable();
            $table->enum('type', ['free', 'money', 'sponsored']);
            $table->integer('duration_days');
            $table->decimal('stake_amount', 10, 2)->nullable();
            $table->enum('proof_method', ['photo', 'api', 'referee']);
            $table->enum('status', ['active', 'completed', 'cancelled'])->default('active');
            $table->foreignId('creator_id')->constrained('users')->onDelete('cascade');
            $table->foreignId('tribe_id')->nullable()->constrained('tribes')->onDelete('set null');
            $table->timestamps();
        });

        Schema::create('stakes', function (Blueprint $table) {
            $table->id();
            $table->foreignId('challenge_id')->constrained('challenges')->onDelete('cascade');
            $table->foreignId('user_id')->constrained('users')->onDelete('cascade');
            $table->decimal('amount', 10, 2);
            $table->enum('status', ['pending', 'won', 'forfeited'])->default('pending');
            $table->integer('proof_id')->nullable();
            $table->timestamps();
        });

        Schema::create('verifications', function (Blueprint $table) {
            $table->id();
            $table->foreignId('stake_id')->constrained('stakes')->onDelete('cascade');
            $table->enum('type', ['photo', 'api', 'referee']);
            $table->boolean('result');
            $table->string('external_id')->nullable();
            $table->float('ai_confidence')->nullable();
            $table->timestamps();
        });

        Schema::create('tribe_members', function (Blueprint $table) {
            $table->foreignId('user_id')->constrained('users')->onDelete('cascade');
            $table->foreignId('tribe_id')->constrained('tribes')->onDelete('cascade');
            $table->timestamp('joined_at')->useCurrent();
            $table->primary(['user_id', 'tribe_id']);
        });

        Schema::create('notifications', function (Blueprint $table) {
            $table->id();
            $table->foreignId('user_id')->constrained('users')->onDelete('cascade');
            $table->string('type');
            $table->json('payload')->nullable();
            $table->boolean('read')->default(false);
            $table->timestamps();
        });
    }

    public function down(): void
    {
        Schema::dropIfExists('notifications');
        Schema::dropIfExists('tribe_members');
        Schema::dropIfExists('verifications');
        Schema::dropIfExists('stakes');
        Schema::dropIfExists('challenges');
        Schema::dropIfExists('tribes');
        Schema::dropIfExists('users');
    }
};