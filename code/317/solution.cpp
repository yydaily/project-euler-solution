#include <iostream>
#include <cmath>
#include <iomanip>

using namespace std;

double volume(double height, double speed, double gravity) {
    double scale = speed * speed / gravity;
    double peak = height + scale / 2;
    return acos(-1.0) * scale * peak * peak;
}

int main() {
    cout << fixed << setprecision(4) << volume(100, 20, 9.81) << '\n';
}
