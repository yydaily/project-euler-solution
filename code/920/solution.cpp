#include <iostream>
#include <map>
const int primes[] = {2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41, 43, 47, 53};
int powers[16];
std::map<int, long long> best;

long long minimum(int count, int k, long long limit) {
    int extra = count;
    int need[16] = {};
    for (int i = 0; k > 1; ++i) {
        while (k % primes[i] == 0) {
            k /= primes[i];
            ++need[i];
            if (need[i] == 1) --extra;
        }
    }
    if (extra < 0) return 0;
    for (int i = 0; extra > 0; ++i) {
        if (need[i] == 0) {
            need[i] = 1;
            --extra;
        }
    }

    // Assign the smallest sufficient exponent to each prime, largest prime first.
    int used = 0;
    long long x = 1;
    for (int i = 15; i >= 0; --i) {
        if (need[i] == 0) continue;
        int j = count - 1;
        while (j >= 0 && ((used & (1 << j)) != 0 || powers[j] < need[i])) --j;
        if (j < 0) return 0;
        used |= 1 << j;
        for (int e = 0; e < powers[j]; ++e) {
            if (x > limit / primes[i]) return 0;
            x *= primes[i];
        }
    }
    return x;
}

void visit(int depth, int cap, long long bound, int k, long long limit) {
    auto it = best.find(k);
    long long upper = it == best.end() ? limit : it->second - 1;
    if (bound <= upper) {
        long long x = minimum(depth, k, upper);
        if (x > 0) best[k] = x;
    }

    // Children have different divisor counts, so keep the original limit.

    for (int e = 1; e <= cap && bound <= limit / primes[depth]; ++e) {
        bound *= primes[depth];
        powers[depth] = e;
        visit(depth + 1, e, bound, k * (e + 1), limit);
    }
}

long long solve(long long limit) {
    best.clear();
    visit(0, 53, 1, 1, limit);
    long long total = 0;
    for (auto entry : best) total += entry.second;
    return total;
}

int main() {
    std::cout << solve(10000000000000000) << '\n';
}
