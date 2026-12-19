#include <iostream>
#include <vector>
#include <iomanip>
#include <algorithm>
#include <cmath>

int length[51], count[51];
double fact[101];
const double PI = std::acos(-1.0);

double area(int size) {
    double lo = 0, hi = 1.0/length[0];
    double angle = count[0]*PI/2;
    for (int i = 1; i < size; ++i)
        angle += count[i]*std::asin(length[i]*hi);
    bool outside = angle < PI;
    // Bisect x=1/(2R). Outside the polygon the longest side uses a major arc.
    for (int it = 0; it < 44; ++it) {
        double x = (lo+hi)/2;
        angle = 0;
        for (int i = 0; i < size; ++i) {
            int sign = outside && i == 0 ? -1 : 1;
            angle += sign*count[i]*std::asin(length[i]*x);
        }
        if (outside ? angle > 0 : angle < PI) lo = x;
        else hi = x;
    }
    double x = (lo+hi)/2, value = 0;
    for (int i = 0; i < size; ++i) {
        int sign = outside && i == 0 ? -1 : 1;
        double y = length[i]*x;
        value += sign*count[i]*length[i]*std::sqrt(std::max(0.0, 1-y*y));
    }
    return value/(4*x);
}

double partitions(int extra, int cap, int left, int size) {
    if (extra == 0) {
        length[size] = 1;
        count[size] = left;
        return area(size+1)/fact[left];
    }
    double total = 0;
    for (int d = std::min(cap, extra); d >= 1; --d) {
        length[size] = d+1;
        for (int t = d == 1 ? extra : 1; t*d <= extra; ++t) {
            count[size] = t;
            total += partitions(extra-d*t, d-1, left-t, size+1)/fact[t];
        }
    }
    return total;
}

double solve(int limit) {
    fact[0] = 1;
    for (int i = 1; i <= 2*limit; ++i) fact[i] = fact[i-1]*i;
    double total = 0;
    for (int n = 3; n <= limit; ++n) {
        double ways = fact[2*n-4]/fact[n-1]/fact[n-3];
        total += partitions(n-3, n-3, n, 0)*fact[n]/ways;
    }
    return total;
}

int main() {
    std::cout << std::fixed << std::setprecision(6) << solve(50) << '\n';
}
