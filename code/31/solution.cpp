#include <array>
#include <iostream>
using namespace std;

int main() {
    constexpr int target  = 200;
    constexpr int coins[] = {1, 2, 5, 10, 20, 50, 100, 200};
    array<int, target + 1> ways{};
    ways[0] = 1;

    // Count each combination once by processing denominations in order. Ascending amounts allow reuse.
    for (int coin : coins)
        for (int amount = coin; amount <= target; ++amount)
            ways[amount] += ways[amount - coin];

    cout << ways[target] << '\n';
    return 0;
}
