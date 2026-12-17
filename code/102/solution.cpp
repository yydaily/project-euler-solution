#include <fstream>
#include <iostream>

struct Point {
    int x, y;
};

int cross(Point a, Point b) {
    return a.x * b.y - a.y * b.x;
}

bool contains_origin(Point a, Point b, Point c) {
    int ab = cross(a, b), bc = cross(b, c), ca = cross(c, a);
    return (ab > 0 && bc > 0 && ca > 0) || (ab < 0 && bc < 0 && ca < 0);
}

int main() {
    std::ifstream input("in");
    if (!input)
        input.open("code/102/in");
    if (!input)
        return 1;

    Point a, b, c;
    char comma;
    int count = 0;
    while (input >> a.x >> comma >> a.y >> comma >> b.x >> comma >> b.y
                 >> comma >> c.x >> comma >> c.y)
        count += contains_origin(a, b, c);
    std::cout << count << '\n';
}
