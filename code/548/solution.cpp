#include <iostream>
#include <vector>

const long long LIMIT = 10000000000000000LL;
long long choose[55][55];
std::vector<int> shape(55);

bool matches(long long value, int degree) {
    auto need = shape;
    for (long long p = 2; degree > 0; p += p == 2 ? 1 : 2) {
        if (degree == 1) {
            for (; p*p <= value; p += 2)
                if (value%p == 0) return false;
            return value > 1;
        }
        long long bound = value;
        for (int i = 0; i < degree && bound > 0; i++) bound /= p;
        if (bound == 0) return false;
        int e = 0;
        while (value%p == 0) {
            value /= p;
            ++e;
        }
        if (e > 0 && --need[e] < 0) return false;
        degree -= e;
    }
    return value == 1;
}

long long search(const std::vector<long long>& ways, int degree, int bound) {
    long long total = 0;
    for (int e = 1; e <= bound && degree+e <= 54; ++e) {
        std::vector<long long> next(degree+e+1);
        long long value = 0;
        for (int k = 1; k <= degree; ++k) {
            for (int t = 0; t <= e; ++t) {
                // Insert t pure factors, then distribute e-t remaining copies.
                long long a = choose[k+t][t], b = choose[k+e-1][e-t];
                if (ways[k] > (LIMIT-value)/a/b) return total;
                long long term = ways[k]*a*b;
                next[k+t] += term;
                value += term;
            }
        }
        ++shape[e];
        if (matches(value, degree+e)) total += value;
        total += search(next, degree+e, e);
        --shape[e];
    }
    return total;
}

long long solve() {
    for (int i = 0; i <= 54; ++i) {
        choose[i][0] = choose[i][i] = 1;
        for (int j = 1; j < i; j++) choose[i][j] = choose[i-1][j-1]+choose[i-1][j];
    }
    long long total = 1;
    for (int e = 1; e <= 53; ++e) {
        std::vector<long long> ways(e+1);
        for (int k = 1; k <= e; ++k) ways[k] = choose[e-1][k-1];
        ++shape[e];
        total += search(ways, e, e);
        --shape[e];
    }
    return total;
}

int main() {
    std::cout << solve() << '\n';
}
