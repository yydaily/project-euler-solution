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
        for (int v = -u; v <= u; ++v) {
            int room = 2*n - u*(u+1) - v*(v+1);
            if (room < low*(low+1)) continue;
            int high = (int)((std::sqrt(4*room+1)-1)/2);
            long long part = squares(high) - squares(low-1)
                           + (long long)(high-low+1)*(u*u+v*v);
            ans = (ans + 2*part) % 433494437;
        }
    }
    return ans;
}

int main() {
    std::cout << solve(100000000) << '\n';
}
