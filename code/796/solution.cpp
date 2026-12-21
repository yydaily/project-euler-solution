#include <iostream>
#include <iomanip>

int choose(int n, int k) {
    int c = 1;
    for (int i = 1; i <= k; ++i) c = c*(n-i+1)/i;
    return c;
}

double solve() {
    int weight[541] = {};
    for (int s = 0; s <= 4; ++s) {
        for (int r = 0; r <= 13; ++r) {
            for (int d = 0; d <= 10; ++d) {
                if (s+r+d == 0) continue;
                int u = 540-(10-d)*((4-s)*(13-r)+2);
                int ways = choose(4,s)*choose(13,r)*choose(10,d);
                weight[u] += (s+r+d)%2 == 1 ? ways : -ways;
            }
        }
    }
    // Split before scaling to avoid overflow and cancellation.
    long long scale = 1000000000000000LL, whole = 0, fraction = 0;
    for (int u = 1; u <= 540; ++u) {
        long long x = 541LL*weight[u];
        whole += x/(u+1);
        fraction += x%(u+1)*scale/(u+1);
    }
    return whole + (double)fraction/scale;
}

int main() {
    std::cout << std::fixed << std::setprecision(8) << solve() << '\n';
}
