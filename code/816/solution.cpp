#include <iostream>
#include <iomanip>
#include <algorithm>
#include <vector>
#include <cmath>

constexpr long long MASK = (1LL << 26)-1;

long long closest(std::vector<long long>& a, std::vector<long long>& buf, int l, int r) {
    if (r-l < 2) return 1LL << 60;
    int m = (l+r)/2;
    long long center = a[m] >> 26;
    long long best = closest(a,buf,l,m);
    best = std::min(best, closest(a,buf,m,r));

    // Merge by y, then reuse the buffer for the central strip.
    int i = l, j = m;
    for (int k = l; k < r; ++k) {
        if (j == r || (i < m && (a[i]&MASK) <= (a[j]&MASK))) buf[k] = a[i++];
        else buf[k] = a[j++];
    }
    for (int k = l; k < r; ++k) a[k] = buf[k];
    int size = 0;
    for (int k = l; k < r; ++k) {
        long long x = a[k] >> 26, y = a[k]&MASK;
        if ((x-center)*(x-center) >= best) continue;
        for (int t = size-1; t >= 0; --t) {
            long long dy = y-(buf[t]&MASK);
            if (dy*dy >= best) break;
            long long dx = x-(buf[t] >> 26);
            best = std::min(best, dx*dx+dy*dy);
        }
        buf[size++] = a[k];
    }
    return best;
}

double solve(int n) {
    std::vector<long long> a(n), buf(n);
    long long s = 290797;
    for (int i = 0; i < n; ++i) {
        long long x = s;
        s = s*s%50515093;
        a[i] = (x << 26) | s;
        s = s*s%50515093;
    }
    std::sort(a.begin(), a.end());
    return std::sqrt(closest(a,buf,0,n));
}

int main() {
    std::cout << std::fixed << std::setprecision(9) << solve(2000000) << '\n';
}
