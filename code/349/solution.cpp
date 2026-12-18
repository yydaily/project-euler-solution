#include <iostream>
#include <algorithm>
#include <set>
#include <utility>
#include <vector>

using namespace std;
using i64 = long long;

using Point = pair<int, int>;

i64 solve(i64 steps) {
    const int PERIOD = 104;
    const int dx[] = {0, 1, 0, -1}, dy[] = {1, 0, -1, 0};
    set<Point> black;
    int x = 0, y = 0, dir = 0;
    i64 skipped = 0;
    while (steps > 0) {
        auto old = black;
        int sx = x, sy = y, facing = dir;
        vector<Point> path;
        int length = (int) min(steps, 1LL * PERIOD);
        for (int t = 0; t < length; ++t) {
            Point here = {x, y};
            path.push_back(here);
            if (black.erase(here)) {
                dir = (dir + 3) % 4;
            } else {
                black.insert(here);
                dir = (dir + 1) % 4;
            }
            x += dx[dir];
            y += dy[dir];
        }
        steps -= length;
        int a = x - sx, b = y - sy;
        if (steps < PERIOD || facing != dir || (a == 0 && b == 0)) continue;

        // Compare the entire forward half-plane in the ant's moving frame.
        int edge = 0;
        for (auto [u, v] : path) edge = min(edge, (u - sx) * a + (v - sy) * b);
        set<Point> before, after;
        for (auto [u, v] : old) {
            if ((u - sx) * a + (v - sy) * b >= edge) before.insert({u, v});
        }
        for (auto [u, v] : black) {
            if ((u - x) * a + (v - y) * b >= edge) after.insert({u - a, v - b});
        }
        if (before == after) {
            skipped = steps / PERIOD * ((i64) black.size() - (i64) old.size());
            steps %= PERIOD;
        }
    }
    return skipped + (i64) black.size();
}

int main() {
    cout << solve(1000000000000000000LL) << '\n';
}
