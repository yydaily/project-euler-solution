#include <algorithm>
#include <array>
#include <iostream>
#include <map>
using namespace std;
using i64 = long long;
using State = array<int, 6>;

i64 solve(int n) {
    // Faces already assigned, then wins still needed for A>B, B>C, C>A.
    map<State, i64> dp;
    dp[{0,0,0,19,19,19}] = 1;
    i64 total = 0, choose = 1;
    for (int used = 1; used <= min(n, 18); ++used) {
        map<State, i64> next;
        for (const auto& [state, ways] : dp) {
            auto [a,b,c,u,v,w] = state;
            for (int i = a; i <= 6; ++i) {
                int r = max(0, u - (i-a)*b);
                if (r > 6*(6-i)) break;
                for (int j = b; j <= 6; ++j) {
                    int s = max(0, v - (j-b)*c);
                    if (s > 6*(6-j)) break;
                    for (int k = c; k <= 6; ++k) {
                        if (i == a && j == b && k == c) continue;
                        int t = max(0, w - (k-c)*a);
                        if (t > 6*(6-k)) break;
                        // Rotate to the least (face count, deficit), breaking ties cyclically.
                        int x = 20*i + r, y = 20*j + s, z = 20*k + t;
                        if (x <= y && x < z) next[{i,j,k,r,s,t}] += ways;
                        else if (y <= z && y < x) next[{j,k,i,s,t,r}] += ways;
                        else next[{k,i,j,t,r,s}] += ways;
                    }
                }
            }
        }
        dp.swap(next);
        choose = choose * (n-used+1) / used;
        auto it = dp.find({6,6,6,0,0,0});
        if (it != dp.end()) total += choose * it->second;
    }
    return total / 3;  // Three rotations of each directed cycle.
}

int main() {
    cout << solve(30) << '\n';
}
