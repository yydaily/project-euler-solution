#include <iostream>
#include <vector>
#include <map>
const long long mod = 1001001011;
using Hist = std::map<int, long long>;

long long count(const Hist& hist, int k, bool exact) {
    Hist dist = {{0, 1}};
    for (int i = 0; i < k/2; ++i) {
        Hist next;
        for (auto [x, f] : hist)
            for (auto [y, g] : dist)
                next[x+y] = (next[x+y] + f*g) % mod;
        dist.swap(next);
    }
    int size = dist.size();
    std::vector<int> keys;
    std::vector<long long> freq, pref(size+1);
    for (auto [x, f] : dist) {
        keys.push_back(x);
        freq.push_back(f);
        int j = keys.size();
        pref[j] = (pref[j-1]+f) % mod;
    }

    long long total = 0;
    for (auto [z, f] : hist) {
        int j = size;
        long long pairs = 0;
        for (int i = 0; i < size; ++i) {
            int need = -z-keys[i];
            while (j > 0 && keys[j-1] >= need) --j;
            long long ways = pref[j];
            if (exact) ways = j < size && keys[j] == need ? freq[j] : 0;
            pairs = (pairs + ways*freq[i]) % mod;
        }
        total = (total + f*pairs) % mod;
    }
    return total;
}

long long solve(int n, int k) {
    int scale = 1 << n;
    Hist all, cold;
    std::vector<int> high = {scale, -scale}, low = high;
    for (int size = 2; size <= n; ++size) {
        int half = high.size();
        std::vector<int> u(2*half), d(2*half);
        for (int w = 0; w < 2*half; ++w) {
            int a = high[w%half], b = low[w/2];
            if (a < b) {
                int step = scale;
                while ((a & -step)+step >= b) step /= 2;
                a = b = (a & -step)+step;
                if (size == n) ++cold[a];
            }
            u[w] = a;
            d[w] = b;
            if (size == n) ++all[a];
        }
        high.swap(u);
        low.swap(d);
    }
    return (count(all, k, false) + count(cold, k, true)) % mod;
}

int main() {
    std::cout << solve(20, 7) << '\n';
}
