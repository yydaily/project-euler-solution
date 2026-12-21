#include <iostream>
#include <vector>
#include <algorithm>
#include <iomanip>

long long solve(int n, int m) {
    int limit = std::min(n-m, (60*n + m-1)/m);
    std::vector<int> phi(limit+1);
    for (int i = 1; i <= limit; ++i) phi[i] = i;
    for (int p = 2; p <= limit; ++p)
        if (phi[p] == p)
            for (int j = p; j <= limit; j += p) phi[j] -= phi[j]/p;

    const __int128 unit = 1000000000000000000LL;
    __int128 weight = unit * 1000000, total = 0;

    for (int k = 1; k <= limit; ++k) {
        weight = weight * (n-m-k+1) / (n-k+1);

        total += weight * phi[k];
    }
    return  (long long)((total + unit/2) / unit);
}

int main() {
    long long v = solve(12345678, 12345);
    std::cout << v/1000000 << '.' << std::setw(6) << std::setfill('0') << v%1000000 << '\n';
}
