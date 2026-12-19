#include <iostream>
#include <vector>
#include <algorithm>
#include <cmath>

long long solve(int n) {
    int root = (int)std::sqrt(n);
    std::vector<std::vector<int>> cost(root+1, std::vector<int>(28));
    for (int p = 2; p <= root; ++p) {
        if (cost[p][1] != 0) continue;
        for (int i = 2*p; i <= root; i += p) cost[i][1] = -1;
        // At m = j*p the exponent in m! rises by 1+v_p(j).
        int power = 1, e = 0;
        for (int j = 1; power <= n/p; ++j) {
            int t = j;
            while (power <= n/p) {
                power *= p;
                cost[p][++e] = j*p;
                if (t%p != 0) break;
                t /= p;
            }
        }
    }

    long long total = 0;
    const int block = 1 << 18;
    std::vector<int> remaining(block), need(block);
    for (int lo = 2; lo <= n; lo += block) {
        int len = std::min(block, n-lo+1);
        for (int i = 0; i < len; i++) {
            remaining[i] = lo+i;
            need[i] = 0;
        }
        for (int p = 2; p <= root; ++p) {
            if (cost[p][1] < 0) continue;
            for (int i = (p-lo%p)%p; i < len; i += p) {
                int t = remaining[i]/p, e = 1;
                while (t%p == 0) {
                    t /= p;
                    ++e;
                }
                remaining[i] = t;
                need[i] = std::max(need[i], cost[p][e]);
            }
        }
        for (int i = 0; i < len; i++) total += std::max(need[i], remaining[i]);
    }
    return total;
}

int main() {
    std::cout << solve(100000000) << '\n';
}
