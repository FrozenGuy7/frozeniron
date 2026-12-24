// Host-side test for selectTargetPlayer: which player the enemies attack.
#include "TargetSelection.h"

#include <cstdio>

static int failures = 0;

static void Expect(const int got, const int want, const char *what) {
    if (got != want) {
        std::printf("FAIL: %s: got %d, want %d\n", what, got, want);
        failures++;
    }
}

int main() {
    const float m = TARGET_SWITCH_MARGIN;

    Expect(selectTargetPlayer({}, 0, m), 0, "no players");
    Expect(selectTargetPlayer({30.0f}, 0, m), 0, "one player");

    // the current target stays while the other player is at most `margin` closer
    Expect(selectTargetPlayer({20.0f, 16.0f}, 0, m), 0, "other player 4 m closer: keep");
    Expect(selectTargetPlayer({20.0f, 15.0f}, 0, m), 0, "other player exactly 5 m closer: keep");
    Expect(selectTargetPlayer({20.0f, 14.0f}, 0, m), 1, "other player 6 m closer: switch");
    Expect(selectTargetPlayer({14.0f, 20.0f}, 1, m), 0, "switch back the other way");

    // the current target being nearest keeps it
    Expect(selectTargetPlayer({10.0f, 40.0f}, 0, m), 0, "target is nearest");

    // no valid current target: take the nearest
    Expect(selectTargetPlayer({20.0f, 19.0f}, -1, m), 1, "negative current target");
    Expect(selectTargetPlayer({20.0f, 19.0f}, 5, m), 1, "current target out of range");

    // nobody near any soldier: everyone sits at TARGET_MAX_DISTANCE, keep the target
    Expect(selectTargetPlayer({TARGET_MAX_DISTANCE, TARGET_MAX_DISTANCE}, 1, m), 1, "all far away");

    // ties go to the lowest index
    Expect(selectTargetPlayer({7.0f, 7.0f}, -1, m), 0, "tie, no current target");

    std::printf("%s: %d failure(s)\n", failures == 0 ? "OK" : "FAILED", failures);
    return failures == 0 ? 0 : 1;
}
