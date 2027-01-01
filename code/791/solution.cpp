#include <iostream>
#include <algorithm>
#include <cmath>

long long squares(long long k) {
    return k*(k+1)*(2*k+1)/6;
}

long long solve(int n) {
    long long ans = n >= 3 ? 6 : 0;  // Only (1,1,1,3) has w < 2.
    for (int u = 0; u*(u+1) <= n; ++u) {
        int low = std::max(2, u);
        int limit = 2*n - u*(u+1);
        int high = (int)((std::sqrt(4*limit+1)-1)/2);
        long long below = squares(low-1);
        for (int v = 0; v <= u; ++v) {
            int room = limit - v*(v+1);
            while (high*(high+1) > room) --high;
            if (high < low) break;
            long long count = high-low+1;
            long long part = squares(high) - below + count*(u*u+v*v);
            // The partner -v-1 has the same upper bound and a larger square.
            if (v < u) part += part + count*(2*v+1);
            ans += 2*part;
        }
        ans %= 433494437;
    }
    return ans;
}

int main() {
    std::cout << solve(100000000) << '\n';
}
