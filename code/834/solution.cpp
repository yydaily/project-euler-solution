#include <iostream>
#include <algorithm>
#include <vector>
long long solve(int limit) {
    std::vector<int> spf(limit+1);
    for (int p = 3; p <= limit; p += 2)
        if (!spf[p])
            for (int j = p; j <= limit; j += 2*p)
                if (!spf[j]) spf[j] = p;

    std::vector<long long> odd;
    long long total = 0;
    for (int n = 3; n <= limit; ++n) {
        odd.assign(1, 1);
        for (int side = 0; side < 2; ++side) {
            int x = n-side;
            while (x%2 == 0) x /= 2;
            while (x > 1) {
                int p = spf[x], power = 1, size = odd.size();
                while (x%p == 0) {
                    x /= p;
                    power *= p;
                    for (int i = 0; i < size; ++i) odd.push_back(odd[i]*power);
                }
            }
        }
        long long product = 1LL*n*(n-1);
        for (long long d : odd) total += std::max(d, product/d)-n;
    }
    return total;
}

int main() {
    std::cout << solve(1234567) << '\n';
}
