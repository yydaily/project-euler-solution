#include <iostream>
#include <vector>
#include <iomanip>
#include <algorithm>
#include <cstdlib>

double expected(int m, int n) {
    int low = n+5, high = m+5, width = high-low+1;
    // After halving row zero, a[d][r] stores the symmetric entry (d, d-r).
    std::vector<std::vector<double>> a(high+1, std::vector<double>(width));
    std::vector<double> rhs(high+1);
    for (int d = 0; d <= high; ++d) {
        int t = std::max(0, width-d);
        rhs[d] = width*width*(low+high)/2.0 - t*(t*t-1)/6.0;
        for (int r = 0; r <= d && r < width; ++r) {
            int j = d-r;
            int ways = width-d+std::min(j, low);
            if (j > 0) ways += std::max(0, t-j);
            a[d][r] = -ways;
        }
        a[d][0] += width*width;
    }
    a[0][0] *= 0.5;
    rhs[0] *= 0.5;

    // Eliminate only the lower triangle inside the band.
    for (int k = high; k > 0; --k) {
        int size = std::min(k+1, width);
        for (int r = 1; r < size; ++r) {
            int i = k-r;
            double factor = a[k][r]/a[k][0];
            for (int j = 0; j < size-r; ++j)
                a[i][j] -= factor*a[k][r+j];
            rhs[i] -= factor*rhs[k];
        }
    }
    return rhs[0]/a[0][0] - 5;
}

double solve(int limit) {
    double total = 0;
    for (int m = 2; m <= limit; ++m)
        for (int n = 1; n < m; ++n)
            total += expected(m, n);
    return total;
}

int main() {
    std::cout << std::fixed << std::setprecision(2) << solve(100) << '\n';
}
