#include <iostream>
#include <vector>
#include <iomanip>

long long solve(int n) {
    const long long mod = 1000000000000000000LL;
    std::vector<long long> remaining(n+1);
    std::vector<int> largest(n+1);
    for (int i = 1; i <= n; ++i) remaining[i] = (long long)4*i*i+1;
    long long total = 0;
    for (int i = 1; i <= n; ++i) {
        long long p = remaining[i];
        total = (total+(p > largest[i] ? p : largest[i]))%mod;
        // Neither residue recurs within the range when p > n+i.
        if (p <= 1 || p > n+i) continue;
        for (int sign = -1; sign <= 1; sign += 2) {
            for (int j = (int)p+sign*i; j <= n; j += (int)p) {
                if (p > largest[j]) largest[j] = (int)p;
                while (remaining[j]%p == 0) remaining[j] /= p;
            }
        }
    }
    return total;
}

int main() {
    std::cout << std::setw(18) << std::setfill('0') << solve(10000000) << '\n';
}
