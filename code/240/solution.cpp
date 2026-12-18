#include <iostream>

constexpr int dice = 20, sides = 12, top = 10, target = 70;
long long choose[dice + 1][dice + 1];
long long memo[sides + 1][top + 1][target + 1];
bool seen[sides + 1][top + 1][target + 1];

long long count(int face, int need, int total) {
    if (total < need || total > face * need) return 0;
    auto& ways = memo[face][need][total];
    if (seen[face][need][total]) return ways;
    seen[face][need][total] = true;
    int left = dice - top + need;
    for (int copies = 0; copies <= left; ++copies) {
        if (copies < need) {
            ways += choose[left][copies] * count(face - 1, need - copies, total - copies * face);
        } else if (total == face * need) {
            // All ties at the cutoff are assigned. Other dice are strictly smaller.
            long long rest = 1;
            for (int i = copies; i < left; ++i) rest *= face - 1;
            ways += choose[left][copies] * rest;
        } else {
            break;
        }
    }
    return ways;
}

int main() {
    for (int n = 0; n <= dice; ++n) {
        choose[n][0] = choose[n][n] = 1;
        for (int k = 1; k < n; ++k) choose[n][k] = choose[n - 1][k - 1] + choose[n - 1][k];
    }
    std::cout << count(sides, top, target) << '\n';
}
