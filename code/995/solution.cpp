#include <iostream>
#include <cmath>
#include <iomanip>
#include <sstream>
#include <stdexcept>
#include <vector>
int gcd(int a, int b) {
    return b == 0 ? a : gcd(b, a % b);
}

int power(int g, int i, int p) {
    int r = 1;
    while (i > 0) {
        if (i % 2 == 1) r = r * g % p;
        g = g * g % p;
        i /= 2;
    }
    return r;
}

std::string solve(int n) {
    int limit = 4000000;
    std::vector<bool> composite(limit + 1);
    composite[1] = true;
    for (int i = 2; i*i <= limit; ++i) {
        if (!composite[i]) {
            for (int j = i*i; j <= limit; j += i) composite[j] = true;
        }
    }
    double total = 0;
    for (int p = 3; p < n; p += 2) {
        if (composite[p]) continue;
        int size = p - 1;
        std::vector<int> divs;
        for (int i = 1; i <= size; ++i) {
            if (size % i == 0) divs.push_back(i);
        }
        int g = 2;
        for (;;) {
            bool ok = true;
            for (int d : divs) {
                if (d < size && power(g, d, p) == 1) {
                    ok = false;
                    break;
                }
            }
            if (ok) break;
            ++g;
        }
        std::vector<int> least(p, limit + 1);
        int r = 1;
        for (int i = 1; i < size; ++i) {
            r = r * g % p;
            int order = size / gcd(i, size);
            int q = r;
            while (q < least[order] && composite[q]) q += p;
            if (q < least[order]) least[order] = q;
        }

        // Extend the covered subgroup of size h by a cyclic quotient.
        std::vector<double> best(p, 1e100);
        best[1] = 0;
        for (int h : divs) {
            for (int order : divs) {
                int step = order / gcd(order, h);
                if (step == 1) continue;
                if (least[order] > limit) throw std::runtime_error("increase sieve");
                double cost = best[h] + (step-1) * std::log10(least[order]);
                int dest = h * step;
                if (cost < best[dest]) best[dest] = cost;
            }
        }
        total += best[size];
    }
    int exponent = (int)total;
    std::ostringstream out;
    out << std::fixed << std::setprecision(5) << std::pow(10, total-exponent) << "e" << exponent;
    return out.str();
}

int main() {
    std::cout << solve(20000) << '\n';
}
