#include <iostream>
#include <vector>
#include <stdexcept>

bool flatter(long long dx, long long dy, long long width, long long rise) {
    if (dx <= 100000000000L && width <= 100000000000L)
        return dx*rise > width*dy;
    if (dx/dy != width/rise) return dx/dy > width/rise;
    return (dx%dy)*rise > (width%rise)*dy;
}

int solve(int n) {
    const int limit = 90000000;
    std::vector<bool> composite(limit/2);
    for (int p = 3; p*p < limit; p += 2)
        if (!composite[p/2])
            for (int j = p*p/2; j < limit/2; j += p) composite[j] = true;

    std::vector<long long> x(n);
    std::vector<int> y(n);
    // Put the first summit at the origin.
    int down = 0, peaks = 1;
    for (int p = 3; p < limit && peaks < n; p += 2) {
        if (composite[p/2]) continue;
        if (down == 0) {
            down = p;
        } else {
            x[peaks] = x[peaks-1] + down + p;
            y[peaks] = y[peaks-1] - down + p;
            ++peaks;
            down = 0;
        }
    }
    if (peaks != n) throw std::runtime_error("sieve limit");

    std::vector<int> start(n+1), visible(8*n);
    int size = 0;
    for (int i = 1; i < n; ++i) {
        int j = i-1;
        // The first entry of every nonempty list is implicit.
        while (j > 0) {
            long long width = x[i] - x[j], rise = y[i] - y[j];
            if (flatter(x[j]-x[j-1], y[j]-y[j-1], width, rise)) {
                --j;
            } else {
                int lo = start[j], hi = start[j+1];
                while (lo < hi) {
                    int mid = (lo + hi)/2, k = visible[mid];
                    if (flatter(x[j]-x[k], y[j]-y[k], width, rise)) hi = mid;
                    else lo = mid+1;
                }
                if (lo == start[j+1]) break;
                j = visible[lo];
            }
            if (size == (int)visible.size()) visible.resize(2*size);
            visible[size++] = j;
        }
        start[i+1] = size;
    }
    return size + n - 1;
}

int main() {
    std::cout << solve(2500000) << '\n';
}
