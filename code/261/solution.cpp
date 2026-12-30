#include <cmath>
#include <iostream>
#include <unordered_set>

int main() {
    long long limit = 10000000000L;
    // Equal indices give exactly k = 2*m*(m+1).
    long long last = (static_cast<long long>(std::sqrt(2 * limit + 1)) - 1) / 2;
    long long sum = 2 * last * (last + 1) * (last + 2) / 3;
    std::unordered_set<long long> pivots;
    for (long long base = 1; base * (4 * base + 3) * (4 * base + 3) <= 3 * limit; ++base) {
        // a[j] = (x_j - 1) / 2 for successive powers of a Pell solution.
        long long a[32]{};
        a[1] = base;
        a[2] = 4 * base * (base + 1);
        for (int s = 3; ; ++s) {
            a[s] = (4 * base + 2) * a[s - 1] - a[s - 2] + 2 * base;
            if (a[s] > 3 * limit) break;
            for (int i = 1; 2 * i < s; ++i) {
                long long k = (a[s] + a[i] - a[s - i]) / 2;
                if (k <= limit) pivots.insert(k);
            }
        }
    }
    // Exclude pivots already counted by the equal-index formula.
    for (long long k : pivots) {
        long long r = static_cast<long long>(std::sqrt(2 * k + 1));
        if (r * r != 2 * k + 1) sum += k;
    }
    std::cout << sum << '\n';
}
