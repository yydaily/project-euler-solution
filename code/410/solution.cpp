#include <algorithm>
#include <cmath>
#include <iostream>
#include <unordered_map>
#include <vector>

std::unordered_map<int, long long> cache;

long long divisors(int n) {
    if (cache.count(n)) return cache.at(n);
    int root = (int)std::sqrt(n);
    long long total = -(long long)root * root;
    for (int i = 1; i <= root; ++i) total += 2L * (n / i);
    cache[n] = total;
    return total;
}

long long count(int r, int x) {
    int limit = (int)std::sqrt(std::min(r, x));
    std::vector<int> mu(limit + 1, 1);
    std::vector<bool> composite(limit + 1);
    for (int p = 2; p <= limit; ++p) {
        if (composite[p]) continue;
        for (int i = p; i <= limit; i += p) {
            composite[i] = true;
            mu[i] *= -1;
        }
        for (int i = p * p; i <= limit; i += p * p) mu[i] = 0;
    }

    long long total = 0;
    for (int s = 1; s <= limit; ++s) {
        if (mu[s] == 0) continue;
        int a = r / (s * s), b = x / (s * s);
        long long previous = 0, previousOdd = 0;
        for (int left = 1; left <= std::min(a, b); ) {
            int u = a / left, v = b / left;
            int end = std::min(a / u, b / v);
            long long full = divisors(end);
            long long odd = s % 2 == 0 ? 0 : full - 2 * divisors(end / 2) + divisors(end / 4);
            long long pairs = (long long)u * v;
            total += mu[s] * ((full - previous) * (pairs + pairs % 2)
                            + (odd - previousOdd) * (pairs - pairs % 2));
            previous = full;
            previousOdd = odd;
            left = end + 1;
        }
    }
    return total;
}

int main() {
    std::cout << 2 * count(100000000, 1000000000) << '\n';
}
