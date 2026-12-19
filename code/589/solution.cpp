#include <iostream>
#include <vector>
#include <iomanip>
#include <algorithm>
#include <cstdlib>

double expected(int m, int n) {
    int low = n+5, high = m+5, width = high-low+1, rhs = high+1;
    std::vector<std::vector<double>> a(rhs, std::vector<double>(rhs+1));
    for (int d = 0; d <= high; ++d) {
        a[d][d] = width*width;
        a[d][rhs] = width*width*(low+high)/2.0;
        for (int z = -high; z <= high-d-low; ++z) {
            int left = std::max(low, std::max(low-d, 0)-z);
            int right = std::min(high, high-d-z);
            int ways = std::max(0, right-left+1);
            a[d][std::abs(z)] -= ways;
            if (z > 0) a[d][rhs] -= z*ways;
        }
    }
    // Eliminate every variable except the zero gap.
    for (int k = high; k > 0; --k) {
        for (int i = 0; i < k; ++i) {
            if (a[i][k] == 0) continue;
            double factor = a[i][k]/a[k][k];
            for (int j = 0; j < k; ++j)
                a[i][j] -= factor*a[k][j];
            a[i][rhs] -= factor*a[k][rhs];
        }
    }
    return a[0][rhs]/a[0][0] - 5;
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
