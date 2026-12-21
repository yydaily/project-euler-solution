#include <iostream>

using I = long long;

I solve(int x, int y, int z) {
    // Each direction may be the one with a fixed opposite-face pair.
    I layers = (1LL << x) + (1LL << y) + (1LL << z);
    I pairings = 3 * layers - 12;
    I signs = 1LL << (x + y + z - 1);
    return pairings * signs;
}

int main() {
    std::cout << solve(9, 10, 11) << '\n';
}
