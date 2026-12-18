#include <iostream>
#include <vector>

using namespace std;
using i64 = long long;

i64 countGrids(int limit) {
    vector<bool> composite(limit);
    for (int p = 3; p * p < limit; p += 2) {
        if (composite[p]) continue;
        for (int j = p * p; j < limit; j += 2 * p) composite[j] = true;
    }
    i64 total = limit > 3 ? 2 : 0;  // 2 by 3 and 3 by 2
    for (int p = 5; p < limit; p += 2) {
        if (!composite[p]) total += (1LL * p * p - 1) / 12;
    }
    return total;
}

int main() {
    cout << countGrids(1000000) << '\n';
}
