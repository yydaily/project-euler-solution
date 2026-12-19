#include <iostream>
#include <vector>
#include <iomanip>

double solve(int n) {
    double weight = 0;
    for (int k = 1; k <= n; ++k) {
        int r = (k*k-1)/n, c = (k*k-1)%n;
        weight += 4;
        if (r == 0 || r == n-1) --weight;
        if (c == 0 || c == n-1) --weight;
    }
    double degree = 4.0*n*(n-1);
    return ((weight+n)/(degree+n*n) + weight/degree)/2;
}

int main() {
    std::cout << std::fixed << std::setprecision(12) << solve(1000) << '\n';
}
