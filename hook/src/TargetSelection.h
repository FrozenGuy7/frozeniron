#ifndef HOOK_TARGETSELECTION_H
#define HOOK_TARGETSELECTION_H

// Which player the enemies target. Free of game types so it can be unit-tested on any host (see tests/).

#include <vector>

// soldiers further than that are not taken into account when choosing enemy target
#define TARGET_MAX_DISTANCE 1000.0f
// another player must be at least that much closer to soldiers to become enemy target
#define TARGET_SWITCH_MARGIN 5.0f

// closestSoldierDistance[i] is a distance between player i and the closest soldier
// current target is kept unless another player is closer by more than margin,
// otherwise enemies keep switching targets every update when players are at similar distances
inline int selectTargetPlayer(const std::vector<float> &closestSoldierDistance, const int currentTarget, const float margin) {
    if (closestSoldierDistance.empty()) {
        return 0;
    }

    int nearest = 0;
    for (int i = 1; i < static_cast<int>(closestSoldierDistance.size()); i++) {
        if (closestSoldierDistance[i] < closestSoldierDistance[nearest]) {
            nearest = i;
        }
    }

    if (currentTarget < 0 || currentTarget >= static_cast<int>(closestSoldierDistance.size())) {
        return nearest;
    }

    if (closestSoldierDistance[currentTarget] - closestSoldierDistance[nearest] <= margin) {
        return currentTarget;
    }

    return nearest;
}

#endif // HOOK_TARGETSELECTION_H
