#include <iostream>
#include <vector>

using namespace std;
using i64 = long long;

i64 solve(int limit) {
    vector<int> g = {0, 1, 2};
    i64 position = 0, last = 0, i = 1, n = 1, answer = 0;
    // G(i) = v for a run of G(v) successive indices i.
    for (int v = 1; n < limit; ++v) {
        if (v == (int) g.size()) {
            g.push_back(1 + g[v - g[g[v - 1]]]);
        }
        for (int r = 0; r < g[v]; ++r, ++i) {
            i64 end = position + i * v;
            while (n < limit && n * n * n <= end) {
                answer += last + (n * n * n - position + i - 1) / i;
                ++n;
            }
            position = end;
            last += v;
        }
    }
    return answer;
}

int main() {
    cout << solve(1000000) << '\n';
}
