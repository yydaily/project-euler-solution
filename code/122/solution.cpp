#include <algorithm>
#include <bitset>
#include <iostream>

constexpr int limit = 200;

bool search(int chain[], int depth, int target, int remaining) {
    if (chain[depth] == target)
        return true;
    if (remaining == 0)
        return false;

    // After this step only remaining - 1 doublings are possible.
    int factor = 1 << (remaining - 1);
    int lower = std::max(chain[depth] + 1, (target + factor - 1) / factor);
    std::bitset<limit + 1> seen;
    if (remaining == 2)
        for (int i = 0; i <= depth; ++i)
            seen[chain[i]] = true;
    for (int i = depth; i >= 0 && 2 * chain[i] >= lower; --i) {
        for (int j = i; j >= 0; --j) {
            int value = chain[i] + chain[j];
            if (value < lower)
                break;
            if (value > target || seen[value])
                continue;
            seen[value] = true;
            if (value == target)
                return true;
            if (remaining == 2) {
                // The final sum must use value, or it was already a one-step candidate.
                if (2 * value == target || (target - value <= chain[depth] && seen[target - value]))
                    return true;
                continue;
            }
            chain[depth + 1] = value;
            if (search(chain, depth + 1, target, remaining - 1))
                return true;
        }
    }
    return false;
}

int minimumSteps(int target) {
    int chain[limit] = {1};
    int steps = 0;
    while ((1 << steps) < target)
        ++steps;
    while (!search(chain, 0, target, steps))
        ++steps;
    return steps;
}

int main() {
    int total = 0;
    for (int k = 1; k <= limit; ++k)
        total += minimumSteps(k);
    std::cout << total << '\n';
}
