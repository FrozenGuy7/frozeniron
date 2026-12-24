#ifndef HOOK_DYNAMITECORE_H
#define HOOK_DYNAMITECORE_H
#include "BossQuietNextActionTaskActionCondition.h"
#include "Config.h"
#include "EmblemInfo.h"
#include "ScriptVarResult.h"
#include "Tpp/BossQuietActionTask.h"
#include "Tpp/TppNPCLifeState.h"
#include "Tpp/TppTypes.h"

#include <atomic>
#include <chrono>
#include <filesystem>
#include <thread>

namespace Dynamite {
    class DynamiteCore {
      public:
        DynamiteCore();
        void WithConfig(Config *);

        int GetMemberCount() const;
        int GetNearestPlayer() const;
        static Vector3 GetPlayerPosition(int index);
        static ENPCLifeState GetSoldierLifeStatus(int objectID);
        static Vector3 GetSoldierPosition(int objectID);
        static EmblemInfo GetEmblemInfo();
        static ScriptVarResult GetSVar(const std::string &catName, const std::string &varName);
        static void *GetEmblemEditorSystemImpl();
        void CreateEmblem(EmblemInfo info);
        void RemoveOpponentEmblemTexture();
        void StartNearestEnemyThread();
        void StopNearestEnemyThread();
        bool IsNearestEnemyThreadRunning() const;
        // call every frame from the game (Lua) thread, recalculates target player every 500ms while enabled
        void UpdateNearestEnemy();
        unsigned int GetOffensePlayerID() const;
        unsigned int GetDefensePlayerID() const;
        void ResetState();
        void SetSessionCreated(bool v);
        bool GetSessionCreated() const;
        void SetHostSessionCreated(bool v);
        bool GetHostSessionCreated() const;
        void SetSessionConnected(bool v);
        bool GetSessionConnected() const;
        void SetEmblemCreated(bool v);
        bool GetEmblemCreated() const;
        static unsigned short GetActiveEquipmentID(uint32_t playerID);
        static unsigned short GetEquipIDInSlot(uint32_t playerID, uint32_t slotID, uint32_t index);
        void BossQuietSetNextActionTask(uint32_t param_1, BossQuietActionTask *actionTask, BossQuietNextActionTaskActionCondition actionType) const;

      private:
        bool sessionCreated = false;
        bool sessionConnected = false;
        bool emblemCreated = false;
        bool hostSessionCreated = false;
        std::atomic<unsigned int> offensePlayerID = 0;
        unsigned int defensePlayerID = 15;
        Config *cfg = nullptr;
        // nearest player targeting used to run on its own thread and call game functions from there,
        // now it is driven from the game's Lua update (UpdateNearestEnemy)
        std::atomic<bool> nearestEnemyEnabled = false;
        std::chrono::steady_clock::time_point nextNearestEnemyUpdate{};
    };
}

#endif // HOOK_DYNAMITECORE_H
