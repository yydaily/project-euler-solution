#include <iostream>
#include <vector>
using namespace std;
using i64 = long long;

i64 solve(int n) {
    vector<bool> composite(n+1);
    for (int p = 2; p*p <= n; ++p)
        if (!composite[p])
            for (int r = p*p; r <= n; r += p) composite[r] = true;

    // Local counts for a pair of angles, one angle, and two equal angles.
    vector<int> pairs(n+1, 1), single(n+1, 1), equal(n+1, 1);
    for (int p = 5; p <= n; p += 4) {
        if (composite[p]) continue;
        i64 power = p;
        for (int e = 1; power <= n; ++e, power *= p) {
            for (int r = power; r <= n; r += power) {
                pairs[r] = pairs[r] / (3*e*(e-1)+1) * (3*e*(e+1)+1);
                single[r] = single[r] / (2*e-1) * (2*e+1);
                if (e % 2 == 0) equal[r] = equal[r] / (e-1) * (e+1);
            }
        }
    }
    i64 sum = 0;
    for (int r = 1; r <= n; ++r) {
        i64 triangles = (2*pairs[r] - 3*single[r] + 3*equal[r] - 2) / 6;
        sum += r * triangles;
    }
    return sum;
}

int main() {
    cout << solve(10000000) << '\n';
}
