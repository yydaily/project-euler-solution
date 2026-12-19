#include <cmath>
#include <iostream>
#include <vector>

long long unrestricted(long long x) {
    long long split = (long long) std::cbrt(x);
    long long total = 0;
    for (long long b = 2; b <= split; b++) {
        long long m = x / b;
        for (long long c = b + 1; c < 2 * b; c++) total += m / c;
    }
    long long last = x / ((split + 1) * (split + 1));
    for (long long k = 1; k <= last; k++) {
        long long m = x / k;
        // Up to full every c in (b, 2b) is admissible.
        long long full = (long long) std::sqrt(m / 2);
        if (full < split) full = split;
        total += (full - split) * (full + split - 1) / 2;
        for (long long b = full + 1; b * b <= m; b++) total += m / b - b;
    }
    return total;
}

int main() {
    long long limit = 1000000000000L;
    int bound = (int) std::sqrt(limit / 6);
    std::vector<int> mu(bound + 1);
    mu[1] = 1;
    for (int i = 1; i <= bound; i++)
        if (mu[i] != 0)
            for (int j = i + i; j <= bound; j += i) mu[j] -= mu[i];
    long long answer = 0;
    for (int d = 1; d <= bound; d++)
        if (mu[d] != 0) answer += mu[d] * unrestricted(limit / d / d);
    std::cout << (answer) << '\n';
}
