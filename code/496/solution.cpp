#include <iostream>
#include <vector>
#include <algorithm>
#include <cmath>

long long unrestricted(long long n) {
    long long total = 0;
    for (long long y = 2; y*y <= n; y++) {
        long long limit = n/y, end = std::min(2*y-1, limit);
        for (long long x = y+1; x <= end; ) {
            // All x in this interval allow the same range of scale factors.
            long long q = limit/x, last = std::min(end, limit/q);
            long long sum = (x+last)*(last-x+1)/2;
            total += y*sum*(q*(q+1)/2);
            x = last+1;
        }
    }
    return total;
}

long long solve(int n) {
    int limit = (int)std::sqrt(n/6);
    std::vector<int> mu(limit+1);
    mu[1] = 1;
    long long total = 0;
    for (int d = 1; d <= limit; d++) {
        if (mu[d] == 0) continue;
        for (int j = 2*d; j <= limit; j += d) mu[j] -= mu[d];
        total += mu[d]*d*d*unrestricted(n/(d*d));
    }
    return total;
}

int main() {
    std::cout << solve(1000000000) << '\n';
}
