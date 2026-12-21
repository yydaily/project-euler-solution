#include <iostream>
#include <algorithm>
#include <vector>
#include <cmath>
#include <utility>

constexpr long long MOD = 1234567891;
struct Pile {
    int age;
    std::vector<int> row;
};

long long solve(int n, long long rounds) {
    std::vector<Pile> piles;
    int total = 0;
    for (int i = 2; i <= n; ++i) {
        std::vector<int> row;
        int v = i;
        for (int p = 2; v > 1; ++p) {
            if (p*p > v) p = v;
            while (v%p == 0) {
                row.push_back(p);
                v /= p;
                ++total;
            }
        }
        piles.push_back({0, std::move(row)});
    }
    int cap = (int)std::sqrt(2*total)+1;
    for (int t = 0; ; ++t) {
        if (t == rounds) {
            long long sum = 0;
            for (const auto& p : piles) {
                long long v = 1;
                for (int i = p.age; i < (int)p.row.size(); ++i) v = v*p.row[i]%MOD;
                sum = (sum+v)%MOD;
            }
            return sum;
        }
        std::vector<int> row;
        std::vector<Pile> next;
        for (auto& p : piles) {
            row.push_back(p.row[p.age++]);
            if (p.age < (int)p.row.size()) next.push_back(std::move(p));
        }
        std::sort(row.begin(), row.end());
        next.push_back({0, std::move(row)});
        piles.swap(next);
        int now = t+1;
        if (now < n || now%2048 != 0) continue;

        // Each slot k has k phases. Missing factors sort last.
        std::vector<std::vector<int>> slots(cap+1, std::vector<int>(cap,n+1));
        bool stable = true;
        for (const auto& p : piles) {
            if ((int)p.row.size() > cap) {
                stable = false;
                break;
            }
            for (int k = p.age+1; k <= (int)p.row.size(); ++k) slots[k][p.age] = p.row[k-1];
        }
        int last = 0;
        for (int k = 1; k <= cap; ++k) {
            int high = 0;
            for (int a = 0; a < k; ++a) {
                if (slots[k][a] < last) stable = false;
                high = std::max(high, slots[k][a]);
            }
            last = high;
        }
        if (!stable) continue;
        long long answer = 0;
        for (int age = 0; age < cap; ++age) {
            long long v = 1;
            bool active = false;
            for (int k = age+1; k <= cap; ++k) {
                int phase = (int)(((now+age-rounds)%k+k)%k);
                int p = slots[k][phase];
                if (p > n) break;
                v = v*p%MOD;
                active = true;
            }
            if (active) answer += v;
        }
        return answer%MOD;
    }
}

int main() {
    std::cout << solve(10000, 10000000000000000) << '\n';
}
