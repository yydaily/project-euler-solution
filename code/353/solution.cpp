#include <iostream>
#include <algorithm>
#include <vector>
#include <cmath>
#include <set>
#include <iomanip>

using namespace std;
using i64 = long long;

struct Point {
    int x, y, z;
};

vector<Point> stations(int r) {
    vector<int> bad(2 * r + 1, 1);
    for (int p = 3; p <= 2 * r; p += 4) {
        if (bad[p] != 1) continue;
        for (int k = p; k <= 2 * r; k += p) {
            int t = bad[k / p];
            bad[k] = t % p == 0 ? t / p : t * p;
        }
    }
    vector<vector<Point>> pairs(2 * r + 1);
    for (int a = 0; a * a <= 2 * r; ++a) {
        for (int b = 0; b <= a && a * a + b * b <= 2 * r; ++b) {
            pairs[a * a + b * b].push_back({a, b, 0});
        }
    }

    vector<Point> points;
    points.push_back({0, 0, -r});
    for (int z = 1 - r; z < r; ++z) {
        int u = r - z, v = r + z, g = bad[u];
        if (g != bad[v]) continue;
        // Multiply Gaussian factors, allowing either conjugate.
        set<int> seen;
        for (Point a : pairs[u / g]) {
            for (Point b : pairs[v / g]) {
                for (int sign = -1; sign <= 1; sign += 2) {
                    int x = abs(a.x * b.x - sign * a.y * b.y) * g;
                    int y = abs(a.y * b.x + sign * a.x * b.y) * g;
                    if (seen.insert(max(x, y)).second) {
                        points.push_back({max(x, y), min(x, y), z});
                    }
                }
            }
        }
    }
    points.push_back({0, 0, r});
    return points;
}

double relax(Point p, Point q, double cost, double best, int r) {
    double dz = p.z - q.z;
    if (cost + dz * dz >= best) return best;
    double dx = p.x - q.x, dy = p.y - q.y;
    double chord2 = dx * dx + dy * dy + dz * dz;
    if (cost + chord2 >= best) return best;
    double arc = 2 * r * asin(sqrt(chord2) / (2 * r));
    return min(best, cost + arc * arc);
}

double risk(int r) {
    auto a = stations(r);
    a.erase(a.begin(), find_if(a.begin(), a.end(), [](Point p) { return p.z >= 0; }));
    int size = a.size(), next = size - 1;
    vector<double> dist(size, 1e30);
    dist[next] = 0;
    // Seed upper bounds with feasible paths in descending height order.
    // The window only affects speed. Dijkstra still checks all remaining pairs.
    for (int i = next - 1; i >= 0; --i) {
        for (int j = i + 1; j < size && j <= i + 128; ++j) {
            dist[i] = relax(a[j], a[i], dist[j], dist[i], r);
        }
    }
    while (size > 1) {
        Point p = a[next];
        double cost = dist[next];
        // Keep the settled points and their final distances at the back.
        --size;
        swap(a[next], a[size]);
        swap(dist[next], dist[size]);
        next = 0;
        for (int j = 0; j < size; ++j) {
            dist[j] = relax(p, a[j], cost, dist[j], r);
            if (dist[j] < dist[next]) next = j;
        }
    }

    // Join a northern path to the reflection of another such path.
    double answer = 1e30;
    for (int i = 0; i < int(a.size()); ++i) {
        Point p = a[i];
        p.z = -p.z;
        if (dist[i] + 1.0 * p.z * p.z >= answer) continue;
        for (int j = 0; j <= i; ++j)
            answer = relax(p, a[j], dist[i] + dist[j], answer, r);
    }
    double halfCircle = acos(-1.0) * r;
    return answer / (halfCircle * halfCircle);
}

double solve() {
    double total = 0;
    for (int n = 1; n <= 15; ++n) total += risk((1 << n) - 1);
    return total;
}

int main() {
    cout << fixed << setprecision(10) << solve() << '\n';
}
