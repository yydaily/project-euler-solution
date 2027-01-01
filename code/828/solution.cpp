#include <iostream>
#include <climits>
#include <algorithm>
#include <fstream>
#include <stdexcept>
#include <unordered_set>
#include <vector>
int score(int target, const int numbers[6]) {
    if (target <= 0) return 0;
    int cost[64]{};
    std::vector<int> order;
    std::unordered_set<int> values[64];
    for (int i = 0; i < 6; ++i) values[1 << i].insert(numbers[i]);
    for (int m = 1; m < 64; ++m) {
        order.push_back(m);
        for (int i = 0; i < 6; ++i)
            if (m & (1 << i)) cost[m] += numbers[i];
    }
    std::sort(order.begin(), order.end(), [&](int a, int b) { return cost[a] < cost[b]; });
    for (int m : order) {
        auto& out = values[m];
        for (int a = (m-1)&m; a; a = (a-1)&m) {
            int b = m ^ a;
            if (a > b) continue;
            if (m == 63) {
                int left = values[a].size() <= values[b].size() ? a : b;
                const auto& small = values[left];
                const auto& other = values[m ^ left];
                for (int x : small) {
                    if (other.count(target-x) || other.count(x-target) || other.count(target+x)
                            || (target%x == 0 && other.count(target/x))
                            || (x%target == 0 && other.count(x/target))
                            || (x <= INT_MAX/target && other.count(x*target)))
                        return cost[m];
                }
                continue;
            }
            for (int x : values[a]) for (int y : values[b]) {
                int hi = std::max(x,y), lo = std::min(x,y);
                out.insert(x+y);
                out.insert(x*y);
                if (hi > lo) out.insert(hi-lo);
                if (hi % lo == 0) out.insert(hi/lo);
            }
        }
        if (out.count(target)) return cost[m];
    }
    return 0;
}

long long solve() {
    std::ifstream file("data");
    if (!file) throw std::runtime_error("Cannot open data");
    constexpr int mod = 1005075251;
    long long total = 0, weight = 1;
    int target, numbers[6];
    while (file >> target) {
        char sep;
        for (int& x : numbers)
            if (!(file >> sep >> x)) throw std::runtime_error("Incomplete row");
        weight = weight*3 % mod;
        total = (total + weight*score(target, numbers)) % mod;
    }
    return total;
}

int main() {
    std::cout << solve() << '\n';
}
