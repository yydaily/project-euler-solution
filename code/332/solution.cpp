#include <iostream>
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
            if (z*z == rest) {
                points.push_back({x, y, z});
                if (z != 0) points.push_back({x, y, -z});
            }
        }
    }

    // Fix a representative of the first vertex under signed permutations.
    i64 top = r, bottom = 1;
    for (Point a : points) {
        if (a.x < a.y || a.y < a.z || a.z < 0) continue;
        for (int i = 0; i < (int) points.size(); ++i) {
            Point b = points[i];
            int u = a.y*b.z - a.z*b.y;
            int v = a.z*b.x - a.x*b.z;
            int w = a.x*b.y - a.y*b.x;
            int base = square + a.x*b.x + a.y*b.y + a.z*b.z;
            for (int j = i + 1; j < (int) points.size(); ++j) {
                Point c = points[j];
                int det = abs(u*c.x + v*c.y + w*c.z);
                if (det == 0) continue;
                int den = base + (a.x+b.x)*c.x + (a.y+b.y)*c.y + (a.z+b.z)*c.z;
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
