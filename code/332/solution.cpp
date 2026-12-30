#include <iostream>
#include <algorithm>
#include <cmath>
#include <iomanip>
#include <vector>

using namespace std;
using i64 = long long;

struct Point {
    int x, y, z;
};

double smallest(int r) {
    int square = r * r;
    vector<Point> points;
    for (int x = -r; x <= r; ++x) {
        for (int y = -r; y <= r; ++y) {
            int rest = square - x*x - y*y;
            if (rest < 0) continue;
            int z = (int) sqrt(rest);
            // One point per antipodal pair.
            if (z*z == rest && (z > 0 || y > 0 || (y == 0 && x > 0)))
                points.push_back({x, y, z});
        }
    }

    // Fix a representative of the first vertex under signed permutations.
    i64 top = r, bottom = 1;
    for (Point a : points) {
        if (a.x < a.y || a.y < a.z || a.z < 0) continue;
        // Choose the first vertex with largest absolute coordinate.
        vector<Point> choices;
        for (Point p : points)
            if (max({abs(p.x), abs(p.y), abs(p.z)}) <= a.x) choices.push_back(p);
        for (int i = 0; i < (int) choices.size(); ++i) {
            Point b = choices[i];
            int u = a.y*b.z - a.z*b.y;
            int v = a.z*b.x - a.x*b.z;
            int w = a.x*b.y - a.y*b.x;
            int ab = a.x*b.x + a.y*b.y + a.z*b.z;
            for (int j = i + 1; j < (int) choices.size(); ++j) {
                Point c = choices[j];
                int det = abs(u*c.x + v*c.y + w*c.z);
                if (det == 0 || det * bottom >= 4 * square * top) continue;
                int ac = a.x*c.x + a.y*c.y + a.z*c.z;
                int bc = b.x*c.x + b.y*c.y + b.z*c.z;
                // Maximize over both signs of each other vertex.
                int den = square + max(ab + abs(ac + bc), -ab + abs(ac - bc));
                if (det * bottom < top * den) {
                    top = det;
                    bottom = den;
                }
            }
        }
    }
    return 2 * square * atan((double) top / (r * bottom));
}

double solve() {
    double total = 0;
    for (int r = 1; r <= 50; ++r) total += smallest(r);
    return total;
}

int main() {
    cout << fixed << setprecision(6) << solve() << '\n';
}
