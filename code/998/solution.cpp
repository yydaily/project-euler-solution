#include <iostream>
#include <algorithm>
#include <array>
#include <cmath>
#include <numeric>
#include <set>
#include <vector>
using I = long long;
struct Edge { I p, h; };
using Key = std::array<I, 3>;

Key key(I a, I b, I c) {
    Key sides = {a, b, c};
    std::sort(sides.begin(), sides.end());
    return sides;
}

I solve(int n) {
    std::vector<std::vector<Edge>> rows(n+1);
    for (int m = 2; m*m <= 2*n; ++m) {
        for (int t = 1 + m%2; t < m; t += 2) {
            if (std::gcd(m, t) != 1) continue;
            int x = m*m-t*t, y = 2*m*t;
            int side = std::max(x, y), off = std::min(x, y);
            for (int d = 1; d*side <= n; ++d) {
                rows[d*side].push_back({d*off, d*(m*m+t*t)});
            }
        }
    }
    I total = 0;
    for (int size = 1; size <= n; ++size) {
        auto& row = rows[size];
        if (row.empty()) continue;
        I s = size;
        row.push_back({0, s});
        std::set<Key> seen;
        for (int i = 0; i < (int)row.size(); ++i) {
            I p = row[i].p, a = row[i].h;
            for (int j = 0; j <= i; ++j) {
                I q = row[j].p, b = row[j].h;
                bool blocked = p*q + s*(p+q) >= s*s;
                if (blocked && p+q <= s) seen.insert(key(a, b, p+q));

                // Test both endpoints of the open interval of rotations.
                I x = (s-p)*(s-p), y = (s-q)*(s-q);
                if (!blocked && ((p > 0 && x < 2*s*q) || (q > 0 && y < 2*s*p))) continue;
                I r = (I)std::sqrt(x+y);
                if (r*r == x+y) seen.insert(key(a, b, r));
            }
        }
        for (auto sides : seen) total += sides[0] + sides[1] + sides[2];
    }
    return total;
}

int main() {
    std::cout << solve(1000000) << '\n';
}
