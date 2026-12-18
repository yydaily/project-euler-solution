#include <algorithm>
#include <array>
#include <iostream>
#include <map>
#include <tuple>
#include <unordered_map>
#include <vector>

constexpr int N = 18, W = 9, MASK = (1 << W) - 1;
using Int = long long;
struct Move { Int profile; int mask, cost, weight; };

// Pack the components on the frontier as successive nine-bit masks.
Int advance(Int old, int mask) {
    for (Int p = old; p; p >>= W)
        if (!(p & mask)) return -1;
    Int profile = 0;
    int remaining = mask;
    while (remaining) {
        int group = remaining & -remaining;
        int before;
        do {
            before = group;
            group |= ((group << 1) | (group >> 1)) & mask;
            for (Int p = old; p; p >>= W)
                if (p & group) group |= p & mask;
        } while (group != before);
        profile = (profile << W) | group;
        remaining ^= group;
    }
    return profile;
}

const std::vector<Move>& moves(Int old) {
    static std::unordered_map<Int, std::vector<Move>> cache;
    auto [it, fresh] = cache.try_emplace(old);
    auto& result = it->second;
    if (!fresh) return result;
    for (int mask = 1; mask <= MASK; ++mask) {
        Int profile = advance(old, mask);
        if (profile < 0) continue;
        int weight = 0;
        for (int x = 0; x < W; ++x)
            if (mask & (1 << x)) weight += x;
        result.push_back({profile, mask, __builtin_popcount(mask), weight});
    }
    std::sort(result.begin(), result.end(), [](const Move& a, const Move& b) {
        return a.cost < b.cost;
    });
    return result;
}

// Top to bottom. Key bit zero records whether the left edge was touched.
Int rows(bool symmetric) {
    std::array<std::unordered_map<Int, std::vector<Int>>, N> dp;
    dp[0][0] = {1};
    Int total = 0;
    for (int used = 0; used < N; ++used) {
        for (const auto& [key, counts] : dp[used]) {
            for (auto m : moves(key >> 1)) {
                if (used + m.cost > N) break;
                int size = used + (symmetric ? 2*m.cost - (m.mask & 1) : m.cost);
                Int hit = (key | m.mask) & 1;
                int shift = symmetric ? 0 : m.weight;
                if (size < N) {
                    auto& out = dp[size][(m.profile << 1) | hit];
                    if (out.empty()) out.resize(symmetric ? 1 : size * (W - 1) + 1);
                    for (int s = 0; s < int(counts.size()); ++s) out[s + shift] += counts[s];
                } else if (size == N && hit && m.profile <= MASK) {
                    for (int s = 0; s < int(counts.size()); ++s) {
                        int moment = s + shift;
                        if (moment % N == 0 && ((m.mask >> (moment / N)) & 1))
                            total += counts[s];
                    }
                }
            }
        }
        dp[used].clear();
    }
    return total;
}

// Left to right for widths above nine. Mark exactly one support column.
Int columns() {
    using State = std::tuple<Int, int, int, bool>;
    std::map<State, Int> dp;
    dp[{0, 0, 0, false}] = 1;
    Int total = 0;
    for (int x = 0; x < N; ++x) {
        std::map<State, Int> next;
        for (const auto& [state, ways] : dp) {
            auto [profile, used, moment, marked] = state;
            for (auto m : moves(profile)) {
                int size = used + m.cost;
                if (size + std::max(0, W - x) > N) break;
                int s = moment + x * m.cost;
                bool support = !marked && (m.mask & 1);
                if (size == N) {
                    if (m.profile <= MASK && (marked ? s == 0 : support && s == N*x))
                        total += ways;
                    continue;
                }
                int lower = s + (N - size) * (x + 1);
                if (!marked || lower <= 0)
                    next[{m.profile, size, s, marked}] += ways;
                if (support && lower <= N*x)
                    next[{m.profile, size, s - N*x, true}] += ways;
            }
        }
        dp.swap(next);
    }
    return total;
}

int main() {
    std::cout << (rows(false) + columns() + rows(true)) / 2 << '\n';
}
