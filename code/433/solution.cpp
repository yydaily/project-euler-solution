#include <algorithm>
#include <iostream>
#include <vector>

// Sum floor((a*i+b)/m) over 0 <= i < n.
long long floorSum(long long n, long long m, long long a, long long b) {
    long long result = 0;
    while (true) {
        result += (a / m) * n * (n - 1) / 2 + (b / m) * n;
        a %= m;
        b %= m;
        long long y = a * n + b;
        if (y < m) return result;
        n = y / m;
        b = y % m;
        long long t = m;
        m = a;
        a = t;
    }
}

long long count(int x) {
    long long result = 0;
    for (int a = 2; a * a <= x; a++) {
        for (int b = 1; b < a; b++) {
            // First count u >= a. For u <= full all 1 <= v < u work.
            long long full = std::max(a - 1, x / (a + b));
            long long ways = (full - a + 1) * (full + a - 2) / 2;
            ways += floorSum(x / a - full, b, a, x % a);
            int diagonal = std::min(a - 1, (x - a * a) / b);
            result += 2 * ways - diagonal;
        }
    }
    return result;
}

int main() {
    int n = 5000000, limit = n / 5;
    std::vector<int> mu(limit + 1);
    mu[1] = 1;
    for (int i = 1; i <= limit; i++)
        for (int j = 2 * i; j <= limit; j += i) mu[j] -= mu[i];

    long long pairs = 0;
    for (int d = 1; d <= limit; ) {
        int x = n / d, end = n / x, weight = 0;
        while (d <= end) weight += mu[d++];
        if (weight != 0) pairs += weight * count(x);
    }
    long long m = n;
    long long lower = m * (m + 1) / 2 + (m - 1) * (m - 1) / 4 + 2 * pairs;
    std::cout << (2 * lower - m + m * (m - 1) / 2) << '\n';
}
