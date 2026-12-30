#include <cmath>
#include <iostream>
using namespace std;
using i64 = long long;

i64 isqrt(i64 x) {
    i64 r = sqrt((double)x);
    while (r*r > x) --r;
    while ((r+1)*(r+1) <= x) ++r;
    return r;
}

i64 floorSum(i64 n, i64 k, i64 root, i64 low = 0) {
    if (root*root == k) return root*(n-low)*(n+low+1)/2;
    // The current slope is (sqrt(k) + a) / b.
    i64 a = 0, b = 1, result = 0, sign = 1;
    // Both endpoints share the same slope. Equal endpoints cancel.
    while (n > low) {
        i64 q = (root + a) / b, c = q*b - a;
        i64 m = (isqrt(k*n*n) - c*n) / b;
        i64 lower = (isqrt(k*low*low) - c*low) / b;
        result += sign * (q*(n-low)*(n+low+1)/2 + n*m - low*lower);
        n = m;
        low = lower;
        a = c;
        b = (k - c*c) / b;
        sign = -sign;
    }
    return result;
}

i64 countPoints(i64 low, i64 high) {
    i64 total = 0;
    for (i64 k = 1; k <= high*high / ((low+1)*(low+1)); ++k) {
        i64 last = isqrt(high*high / k), root = isqrt(k);
        // Perfect squares include an entire line of boundary points.
        i64 points = (last - low) * (high + (root*root == k));
        points -= floorSum(last, k, root, low);
        total += k % 2 ? points : -points;
    }
    return total;
}

int main() {
    cout << countPoints(2000000, 1000000000) << '\n';
}
