#include <iostream>
#include <array>
#include <climits>
constexpr int primes[] = {2,3,5,7,11,13,17,19,23,29,31,37,41,43,47};
using Row = std::array<int, 64>;

long long search(int i, int limit, long long value, const Row& row,
                 int degree, long long best) {
    if (row[degree/2] >= 10000) return value;
    if (i == 15) return best;
    Row next = row;
    for (int e = 1; e <= limit && value <= (best-1)/primes[i]; ++e) {
        value *= primes[i];
        for (int j = 0; j <= degree; ++j) next[j+e] += row[j];
        best = search(i+1, e, value, next, degree+e, best);
    }
    return best;
}

long long solve() {
    return search(0, 62, 1, Row{1}, 0, LLONG_MAX);
}

int main() {
    std::cout << solve() << '\n';
}
