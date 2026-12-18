#include <iostream>
#include <algorithm>
#include <cmath>

using namespace std;
using i64 = long long;

i64 length(int n) {
    const i64 radius = 1LL << (n - 1);
    const i64 square = radius * radius;
    i64 splits = 1;
    for (i64 side = 2; side <= radius; side *= 2) {
        i64 blocks = radius / side;
        for (i64 start = 0; start < radius; start += side) {
            for (i64 x = start; x <= start + 1; ++x) {
                i64 last = x + side - 1;
                i64 near = (i64) sqrt(square - x * x);
                i64 far = (i64) sqrt(square - last * last);
                // Rows containing black pixels minus completely black rows.
                splits += min(blocks, near / side + 1) + (near + side - 1) / side;
                splits -= far / side + (far + 1) / side;
            }
        }
    }
    return 7 * splits + 2;
}

int main() {
    cout << length(24) << '\n';
}
