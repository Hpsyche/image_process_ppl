FROM ubuntu:20.04 as base

ARG DEBIAN_FRONTEND=noninteractive

RUN apt-get update && \
        apt-get install -y software-properties-common --option=Dpkg::Options::=--force-confdef

# refer to https://www.libvips.org/install.html
RUN echo '##### Install libvips dependencies #####' && \
        apt-get update && \
        apt-get install -y \
        # must have
        build-essential pkg-config libglib2.0-dev libexpat1-dev vim \
        # image type support
        libjpeg-turbo8-dev libpng-dev libgif-dev libwebp-dev librsvg2-dev libtiff5-dev libmatio-dev libcfitsio-dev libnifti-dev libopenexr-dev libpoppler-glib-dev\
        # additional features
        libpango1.0-dev libfftw3-dev libexif-dev liborc-0.4-dev libopenslide-dev libgsf-1-dev liblcms2-dev libimagequant-dev libmagic-dev \
        # fonts
        fonts-noto \
        # libspng build tools
        cmake meson yasm \
        # debug tools
        valgrind \
        # heif
        automake libtool libx265-dev libde265-dev 

ARG MAGICK_VERSION=7.1.1

RUN echo '##### Build imagemagick #####' && \
        cd /tmp && \
        git clone https://github.com/ImageMagick/ImageMagick.git ImageMagick-${MAGICK_VERSION} && \
        cd ImageMagick-${MAGICK_VERSION} && \
        ./configure && \
        make install && \
        ldconfig /usr/local/lib && \
        rm -rf /tmp/ImageMagick*

RUN     apt-get -yqq update && \
        apt-get install -yq --no-install-recommends ca-certificates expat libgomp1 && \
        apt-get autoremove -y && \
        apt-get clean -y

RUN echo '##### Build libcgif #####' && \
        cd /tmp && \
        git clone https://github.com/dloebl/cgif && \
        cd cgif/ && \
        meson setup --prefix=/usr build && \
        meson install -C build && \
        rm -rf /tmp/cgif

ARG LIBSPNG_VERSION=0.7.1

RUN echo '##### Build libspng #####' && \
        cd /tmp && \
        curl -fsSL -o libspng-${LIBSPNG_VERSION}.tar.gz https://github.com/randy408/libspng/archive/refs/tags/v${LIBSPNG_VERSION}.tar.gz && \
        tar zvxf libspng-${LIBSPNG_VERSION}.tar.gz && \
        cd /tmp/libspng-${LIBSPNG_VERSION} && \
        mkdir cbuild && \
        cd cbuild && \
        cmake -ENABLE_OPT=ON .. && \
        make && \
        make install


ARG LIBSAOM_VERSION=release_v2.1
ENV LIBSAOM_VERSION=${LIBSAOM_VERSION}

RUN echo '##### Build libsaom #####' && \
        cd /tmp && \
        git clone --branch ${LIBSAOM_VERSION} https://oauth2:qDPLVfWmRA-vk18Appms@git.garena.com/shopee/live-tech/videotech-libsaom.git && \
        cd videotech-libsaom && \
        cd .. && \
        mkdir build_aom && \
        cd build_aom && \
        cmake ../videotech-libsaom/ -DENABLE_TESTS=0 -DBUILD_SHARED_LIBS=1 && make && make install && \
        ldconfig /usr/local/lib && \
        cd .. && \
        rm -rf videotech-libsaom && \
        rm -rf build_aom


ARG LIBHEIF_VERSION=1.17.6

RUN echo '##### Build libheif #####' && \
        # libheif dependencies
        cd /tmp && \
        curl -fsSLO https://github.com/strukturag/libheif/releases/download/v${LIBHEIF_VERSION}/libheif-${LIBHEIF_VERSION}.tar.gz && \
        tar zvxf libheif-${LIBHEIF_VERSION}.tar.gz && \
        mkdir libheif_build && cd libheif_build && \
        cmake --preset=release ../libheif-${LIBHEIF_VERSION} -DCMAKE_INSTALL_PREFIX=/usr/local && \
        make && \
        make install && \
        ldconfig /usr/local/lib && \
        rm -rf /tmp/libheif*


ARG LIBVIPS_VERSION=8.15.1

RUN echo '##### Build libvips #####' && \
        cd /tmp && \
        curl -OL https://github.com/libvips/libvips/releases/download/v${LIBVIPS_VERSION}/vips-${LIBVIPS_VERSION}.tar.xz && \
        tar xvJf vips-$LIBVIPS_VERSION.tar.xz && \
        cd /tmp/vips-$LIBVIPS_VERSION &&  \
        apt-get update && apt-get install -y libgirepository1.0-dev python3-pip && \
        pip3 install --target=/usr/bin --upgrade meson==0.56.0 && \
        meson build --libdir=lib --buildtype=release -Dintrospection=disabled && \
        cd build && \
        meson compile && \
        meson test && \
        meson install && \
        rm -rf /tmp/vips*


ENV LD_LIBRARY_PATH=/lib/x86_64-linux-gnu:/usr/lib/x86_64-linux-gnu:/usr/local/lib

