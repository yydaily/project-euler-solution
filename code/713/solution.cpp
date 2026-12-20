#include <iostream>
#include <vector>

long long solve(long long n) {
    long long total = 0;
    for (long long i = 1; i * i < n; ++i) {
        long long last = (n - 1) / i;
        // Count (i,i) once and (i,j), (j,i) together for j > i.
        total += n - i * i + (last - i) * (2 * n - i * (i + 1 + last));
    }
    return total;
}

int main() {
    std::cout << solve(10000000) << '\n';
}
