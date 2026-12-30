#include <iostream>
#include <cmath>
#include <iomanip>

double base(double x, double y) {
    return 5000 - 0.005 * (x*x + x*y + y*y) + 12.5 * (x+y);
}

// Outer branch, extended across the ridge to give a convex obstacle.
double height(double x, double y) {
    double q = ((x-750)*(x-750) + (y-750)*(y-750)) * 1e-6 - 0.425;
    return base(x, y) * std::exp(-q);
}

double dx(double x, double y) {
    return 12.5 - 0.005*(2*x+y) - 2e-6*(x-750)*base(x, y);
}

struct Point { double x, y; };

Point boundary(double angle, double level) {
    double u = std::cos(angle), v = std::sin(angle);
    double lo = 0, hi = 1600;
    for (int i = 0; i < 45; ++i) {
        double r = (lo + hi) / 2;
        if (height(750 + r*u, 750 + r*v) > level) lo = r;
        else hi = r;
    }
    return Point{750 + lo*u, 750 + lo*v};
}

double tangent(double endpoint, double level) {
    double lo = -3*std::acos(-1.0)/4, hi = std::acos(-1.0)/4;
    for (int i = 0; i < 55; ++i) {
        double angle = (lo + hi) / 2;
        Point p = boundary(angle, level);
        double dot = (endpoint-p.x)*dx(p.x, p.y) + (endpoint-p.y)*dx(p.y, p.x);
        if ((dot < 0) == (endpoint == 200)) lo = angle;
        else hi = angle;
    }
    return lo;
}

int main() {
    double lo = 0, hi = 1600;
    for (int i = 0; i < 60; ++i) {
        double x = (lo + hi) / 2;
        if (dx(x, 0) > 0) lo = x;
        else hi = x;
    }
    double level = height(lo, 0);
    double start = tangent(200, level), end = tangent(1400, level);
    Point p = boundary(start, level);
    double length = std::hypot(p.x - 200, p.y - 200);
    int steps = 128;
    for (int i = 1; i <= steps; ++i) {
        // Two half chords remove the leading error of a full chord.
        Point mid = boundary(start + (end-start)*(i-0.5)/steps, level);
        Point q = boundary(start + (end-start)*i/steps, level);
        double halves = std::hypot(mid.x - p.x, mid.y - p.y) + std::hypot(q.x - mid.x, q.y - mid.y);
        length += (4 * halves - std::hypot(q.x - p.x, q.y - p.y)) / 3;
        p = q;
    }
    length += std::hypot(p.x - 1400, p.y - 1400);
    std::cout << std::fixed << std::setprecision(3) << length << '\n';
}
