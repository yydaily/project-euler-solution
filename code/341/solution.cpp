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
        i64 length = g[v];
        i64 end = position + v * length * (2*i + length - 1) / 2;
        while (n < limit && n * n * n <= end) {
            i64 offset = n * n * n - position - 1;
            // Assuming all groups have size i*v overshoots by at most one group.
            i64 skip = offset / (i * v);
            i64 used = v * skip * (2*i + skip - 1) / 2;
            if (used > offset) {
                --skip;
                used -= v * (i + skip);
            }
            answer += last + skip * v + 1 + (offset - used) / (i + skip);
            ++n;
        }
        position = end;
        last += v * length;
        i += length;
    }
    return answer;
}

int main() {
    cout << solve(1000000) << '\n';
}
