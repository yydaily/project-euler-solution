#include <iostream>
#include <vector>
#include <map>
#include <utility>

long long gcd(long long a, long long b) {
    while (b != 0) {
        long long r = a%b;
        a = b;
        b = r;
    }
    return a;
}


bool smooth(long long x, int limit) {
    for (int p = 2; p <= limit && x > 1; ++p)
        while (x%p == 0) x /= p;
    return x == 1;
}

using Ratio = std::pair<long long, long long>;

long long solve(int n) {
    std::vector<int> exponents(n+1);
    int size = 0;
    long long remaining = 1;
    bool square = true;
    for (int p = 2; p <= n; ++p) {
        int d = 2;
        while (d*d <= p && p%d != 0) ++d;
        if (d*d <= p) continue;
        int e = 0;
        for (int x = n/p; x > 0; x /= p) e += x;
        exponents[size++] = e;
        remaining *= e+1;
        if (e%2 != 0) square = false;
    }

    std::map<Ratio, long long> states{{{1, 1}, 1}};

    for (int i = 0; i < size; ++i) {
        int e = exponents[i], limit = 1 + exponents[i+1];
        remaining /= e+1;
        std::map<Ratio, long long> next;
        for (const auto& [ratio, ways] : states) {
            auto [a, b] = ratio;
            for (int k = 0; k <= e; ++k) {
                long long x = a*(k+1), y = b*(e-k+1);
                long long g = gcd(x, y);
                x /= g;
                y /= g;
                if (x > remaining || y > remaining) continue;
                if (!smooth(x, limit) || !smooth(y, limit)) continue;
                if (x > y) std::swap(x, y);
                next[{x, y}] += ways;
            }
        }
        states.swap(next);
    }
    long long ordered = states[{1, 1}];
    return (ordered + (square ? 1 : 0))/2;
}

int main() {
    std::cout << solve(100) << '\n';
}
