#include <array>
#include <iostream>
#include <map>
using namespace std;
using Counts = array<long long, 14>;

int extend(int state, int suits) {
    // Read only the old bits, so at most one card of this rank is matched.
    int result = state;
    if (suits & 1) result |= (state & 0x5555) << 1;
    if (suits & 2) result |= (state & 0x3333) << 2;
    if (suits & 4) result |= (state & 0x0F0F) << 4;
    if (suits & 8) result |= (state & 0x00FF) << 8;
    return result;
}

int main() {
    // Bit m means suit subset m can be matched to distinct ranks.
    map<int, Counts> dp;
    dp[1][0] = 1;
    for (int rank = 0; rank < 13; ++rank) {
        map<int, Counts> next;
        for (const auto& [state, ways] : dp) {
            for (int suits = 0; suits < 16; ++suits) {
                int size = __builtin_popcount(suits);
                auto& out = next[extend(state, suits)];
                for (int n = 0; n + size <= 13; ++n) out[n + size] += ways[n];
            }
        }
        dp.swap(next);
    }
    long long total = 0;
    for (const auto& [state, ways] : dp)
        if (state & (1 << 15))
            for (int n = 4; n <= 13; ++n) total += ways[n];
    cout << total << '\n';
}
